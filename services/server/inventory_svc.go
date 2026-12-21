package server

import (
	"fmt"

	"github.com/semaphoreui/semaphore/db"
)

type InventoryService interface {
	GetInventory(projectID int, inventoryID int) (inventory db.Inventory, err error)
}

func NewInventoryService(
	accessKeyRepo db.AccessKeyManager,
	repositoryRepo db.RepositoryManager,
	inventoryRepo InventoryRepository,
	encryptionService AccessKeyEncryptionService,
) InventoryService {
	return &InventoryServiceImpl{
		accessKeyRepo:     accessKeyRepo,
		repositoryRepo:    repositoryRepo,
		encryptionService: encryptionService,
		inventoryRepo:     inventoryRepo,
	}
}

// InventoryRepository reads inventories and the MCP servers of mcp ones.
type InventoryRepository interface {
	db.InventoryManager
	db.McpServerManager
}

type InventoryServiceImpl struct {
	accessKeyRepo     db.AccessKeyManager
	repositoryRepo    db.RepositoryManager
	encryptionService AccessKeyEncryptionService
	inventoryRepo     InventoryRepository
}

func (s *InventoryServiceImpl) GetInventory(projectID int, inventoryID int) (inventory db.Inventory, err error) {
	inventory, err = s.inventoryRepo.GetInventory(projectID, inventoryID)
	if err != nil {
		return
	}

	err = s.fillInventory(&inventory)
	return
}

func (s *InventoryServiceImpl) fillInventory(inventory *db.Inventory) (err error) {
	if inventory.Type == db.InventoryMcp {
		return s.fillMcpServers(inventory)
	}

	if inventory.SSHKeyID != nil {
		inventory.SSHKey, err = s.accessKeyRepo.GetAccessKey(inventory.ProjectID, *inventory.SSHKeyID)
	}

	if err != nil {
		return
	}

	if inventory.BecomeKeyID != nil {
		inventory.BecomeKey, err = s.accessKeyRepo.GetAccessKey(inventory.ProjectID, *inventory.BecomeKeyID)
	}

	if err != nil {
		return
	}

	if inventory.RepositoryID != nil {
		var repo db.Repository
		repo, err = s.repositoryRepo.GetRepository(inventory.ProjectID, *inventory.RepositoryID)
		if err != nil {
			return
		}

		err = s.encryptionService.DeserializeSecret(&repo.SSHKey)
		if err != nil {
			return
		}

		inventory.Repository = &repo
	}

	return
}

// fillMcpServers gives an mcp inventory its enabled servers, each with its
// decrypted token. It runs on the server for a task about to start.
// McpServer.Token is not serialized: a remote runner receives the token only
// as a decrypted access key of its own job (RunnerController).
//
// A server and its token come from one read: read apart, an inventory edit
// in between would send the server's new token to its old URL.
func (s *InventoryServiceImpl) fillMcpServers(inventory *db.Inventory) error {
	servers, err := s.inventoryRepo.GetMcpServersWithTokens(inventory.ProjectID, inventory.ID)
	if err != nil {
		return err
	}

	enabled := make([]db.McpServer, 0, len(servers))
	for _, item := range servers {
		server := item.Server
		if !server.Enabled {
			continue
		}
		if server.TokenKeyID != nil {
			key := item.Token
			if key == nil {
				return fmt.Errorf("token of mcp server %s: secret %d not found in the project", server.Name, *server.TokenKeyID)
			}
			if err = s.encryptionService.DeserializeSecret(key); err != nil {
				return fmt.Errorf("token of mcp server %s: %w", server.Name, err)
			}
			// The secret is edited in the Key Store, apart from the server: it
			// can have lost its value or become a key of another type.
			if key.String == "" {
				return fmt.Errorf("token of mcp server %s: secret %s is empty or not of type %s", server.Name, key.Name, db.AccessKeyString)
			}
			server.Token = key.String
		}
		enabled = append(enabled, server)
	}

	inventory.McpServers = enabled
	return nil
}
