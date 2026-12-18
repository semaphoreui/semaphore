package server

import (
	"errors"
	"fmt"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/common_errors"
	"github.com/semaphoreui/semaphore/pkg/random"
	pro "github.com/semaphoreui/semaphore/pro/services/server"
)

type SecretStorageService interface {
	GetSecretStorage(projectID int, storageID int) (db.SecretStorage, error)
	Update(storage db.SecretStorage) error
	Delete(projectID int, storageID int) error
	GetSecretStorages(projectID int) ([]db.SecretStorage, error)
	Create(storage db.SecretStorage) (res db.SecretStorage, err error)
	SyncSecrets(sync db.SecretSync) error
}

func NewSecretStorageService(
	secretStorageRepo db.SecretStorageManager,
	accessKeyRepo db.AccessKeyManager,
	accessKeyService AccessKeyService,
	encryptionService AccessKeyEncryptionService,
) SecretStorageService {
	return &SecretStorageServiceImpl{
		secretStorageRepo: secretStorageRepo,
		accessKeyRepo:     accessKeyRepo,
		accessKeyService:  accessKeyService,
		encryptionService: encryptionService,
	}
}

type SecretStorageServiceImpl struct {
	secretStorageRepo db.SecretStorageManager
	accessKeyRepo     db.AccessKeyManager
	accessKeyService  AccessKeyService
	encryptionService AccessKeyEncryptionService
}

func (s *SecretStorageServiceImpl) SyncSecrets(sync db.SecretSync) error {
	return pro.SyncSecrets(sync, s.secretStorageRepo, s.accessKeyRepo, s.encryptionService)
}

func (s *SecretStorageServiceImpl) Delete(projectID int, storageID int) error {
	return s.secretStorageRepo.WithSecretStorageLock(projectID, storageID, func(tx db.SecretStorageTx) error {
		encryption := NewAccessKeyEncryptionService(tx, nil, tx, nil)
		keys := NewAccessKeyService(tx, encryption, tx, tx)
		return deleteSecretStorage(tx, keys, projectID, storageID)
	})
}

func deleteSecretStorage(tx db.SecretStorageTx, keysService AccessKeyService, projectID, storageID int) (err error) {
	storage, err := tx.GetSecretStorage(projectID, storageID)
	if err != nil {
		return
	}

	// Checked before anything is removed: a variable group and a key kept in the
	// storage hold its row, and a deletion refused once the credentials are gone
	// leaves a storage that can no longer authenticate.
	refs, err := tx.GetSecretStorageRefs(projectID, storageID)
	if err != nil {
		return
	}

	if len(refs.Environments) > 0 {
		err = fmt.Errorf("%w: the secret storage is used by variable group %q",
			db.ErrInvalidOperation, refs.Environments[0].Name)
		return
	}

	// With sync on, the keys kept in the storage are deleted together with it below.
	if !storage.SyncEnabled && len(refs.AccessKeys) > 0 {
		err = fmt.Errorf("%w: the secret storage is used by key %q",
			db.ErrInvalidOperation, refs.AccessKeys[0].Name)
		return
	}

	if storage.SyncEnabled {
		var syncedKeys []db.AccessKey
		syncedKeys, err = tx.GetAccessKeys(projectID, db.GetAccessKeyOptions{
			IgnoreOwner:     true,
			SourceStorageID: &storageID,
		}, db.RetrieveQueryParams{})
		if err != nil {
			return
		}

		for _, key := range syncedKeys {
			if err = tx.DeleteAccessKey(projectID, key.ID); err != nil && !errors.Is(err, db.ErrNotFound) {
				return
			}
		}
	}

	// Deleted before the storage row: MySQL 8 ignores the inline access_key.storage_id cascade.
	keys, err := keysService.GetAll(projectID, db.GetAccessKeyOptions{
		Owner:     db.AccessKeySecretStorage,
		StorageID: &storageID,
	}, db.RetrieveQueryParams{})
	if err != nil {
		return
	}

	for _, key := range keys {
		if err = keysService.Delete(projectID, key.ID); err != nil && !errors.Is(err, db.ErrNotFound) {
			return
		}
	}

	return tx.DeleteSecretStorage(projectID, storageID)
}

func (s *SecretStorageServiceImpl) GetSecretStorage(projectID int, storageID int) (res db.SecretStorage, err error) {
	return s.secretStorageRepo.GetSecretStorage(projectID, storageID)
}

func (s *SecretStorageServiceImpl) Create(storage db.SecretStorage) (res db.SecretStorage, err error) {
	sourceStorageType := storage.SourceStorageType
	sourceStorageKey := ""

	if !pro.StorageRequiresSecret(storage) {
		// The storage authenticates without credentials stored in Semaphore
		// (for example an AWS IAM role), so no access key is created.
		return s.secretStorageRepo.CreateSecretStorage(storage)
	}

	if storage.Secret == "" {
		err = common_errors.NewUserErrorS("secret must be set")
		return
	}

	if sourceStorageType != nil {
		switch *sourceStorageType {
		case db.AccessKeySourceStorageEnv:
			sourceStorageKey = storage.Secret
		case db.AccessKeySourceStorageFile:
			sourceStorageKey = storage.Secret
		default:
			err = common_errors.NewUserErrorS("unsupported source storage type")
			return
		}
	}

	res, err = s.secretStorageRepo.CreateSecretStorage(storage)

	if err != nil {
		return
	}

	key := db.AccessKey{
		Name:              random.String(10),
		Type:              db.AccessKeyString,
		ProjectID:         &storage.ProjectID,
		Owner:             db.AccessKeySecretStorage,
		StorageID:         &res.ID,
		SourceStorageType: sourceStorageType,
	}

	if sourceStorageKey != "" {
		key.SourceStorageKey = &sourceStorageKey
	} else {
		key.String = storage.Secret
	}

	_, err = s.accessKeyService.Create(key)

	return
}

func (s *SecretStorageServiceImpl) Update(storage db.SecretStorage) (err error) {
	sourceStorageType := storage.SourceStorageType
	sourceStorageKey := ""

	// Checked before the write, so a refused source leaves the storage unchanged.
	if pro.StorageRequiresSecret(storage) && sourceStorageType != nil {
		switch *sourceStorageType {
		case db.AccessKeySourceStorageEnv, db.AccessKeySourceStorageFile:
			sourceStorageKey = storage.Secret
		default:
			err = common_errors.NewUserErrorS("unsupported source storage type")
			return
		}
	}

	err = s.secretStorageRepo.UpdateSecretStorage(storage)
	if err != nil {
		return
	}

	keys, err := s.accessKeyService.GetAll(storage.ProjectID, db.GetAccessKeyOptions{
		Owner:     db.AccessKeySecretStorage,
		StorageID: &storage.ID,
	}, db.RetrieveQueryParams{})

	if err != nil {
		return
	}

	if !pro.StorageRequiresSecret(storage) {
		// The storage switched to ambient credentials (for example an AWS IAM
		// role), so previously stored credentials are removed.
		for _, key := range keys {
			if err = s.accessKeyService.Delete(storage.ProjectID, key.ID); err != nil {
				return
			}
		}
		return
	}

	if len(keys) == 0 {
		if storage.Secret == "" {
			// empty vault token means the user didn't set a new token,
			// so we don't create a new access key.
			return
		}

		newKey := db.AccessKey{
			Name:              random.String(10),
			Type:              db.AccessKeyString,
			ProjectID:         &storage.ProjectID,
			Owner:             db.AccessKeySecretStorage,
			StorageID:         &storage.ID,
			SourceStorageType: sourceStorageType,
		}

		if sourceStorageKey != "" {
			newKey.SourceStorageKey = &sourceStorageKey
		} else {
			newKey.String = storage.Secret
		}

		_, err = s.accessKeyService.Create(newKey)

	} else {
		vault := keys[0]
		if storage.Secret == "" {
			// Do nothing if the vault token is empty,
			// as it means the user haven't set a new token.

			//err = s.keyRepo.DeleteAccessKey(storage.ProjectID, vault.ID)
			return
		}

		vault.OverrideSecret = true
		vault.SourceStorageType = sourceStorageType
		if sourceStorageKey != "" {
			vault.SourceStorageKey = &sourceStorageKey
			vault.String = ""
			// Clear previously persisted encrypted secret when switching to env/file source.
			vault.Secret = nil
		} else {
			vault.SourceStorageKey = nil
			vault.String = storage.Secret
		}

		err = s.accessKeyService.Update(vault)
	}

	return
}

func (s *SecretStorageServiceImpl) GetSecretStorages(projectID int) (storages []db.SecretStorage, err error) {
	return pro.GetSecretStorages(s.secretStorageRepo, projectID)
}
