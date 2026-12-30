package sql

import (
	"database/sql"
	"errors"
	"fmt"
	"regexp"

	"github.com/semaphoreui/semaphore/db"
	"github.com/semaphoreui/semaphore/pkg/tz"
)

func (d *SqlDb) SetSessionVerificationMethod(userID int, sessionID int, verificationMethod db.SessionVerificationMethod) error {
	return nil
}

func (d *SqlDb) VerifySession(userID int, sessionID int) error {
	_, err := d.exec("update session set verified = true where id=? and user_id=?", sessionID, userID)

	return err
}

func (d *SqlDb) CreateSession(session db.Session) (db.Session, error) {
	err := d.Sql().Insert(&session)
	return session, err
}

func (d *SqlDb) CreateAPIToken(tokenType db.APITokenType, token db.APIToken) (db.APIToken, error) {
	if !tokenType.IsValid() {
		return token, fmt.Errorf("invalid token type %q", string(tokenType))
	}
	token.Type = tokenType
	token.Created = db.GetParsedTime(tz.Now())
	err := d.Sql().Insert(&token)
	return token, err
}

func (d *SqlDb) GetAPIToken(tokenID string) (token db.APIToken, err error) {
	err = d.selectOne(&token, d.PrepareQuery("select * from user__token where id=? and expired=false"), tokenID)

	return
}

func (d *SqlDb) ExpireAPIToken(userID int, tokenID string) error {
	return validateMutationResult(d.exec("update user__token set expired=true where id=? and user_id=?", tokenID, userID))
}

func validateAPIToken(token string) error {
	if matched, _ := regexp.MatchString(`^[a-zA-Z0-9-_=]{8,}$`, token); !matched {
		return errors.New("invalid token format")
	}
	return nil
}

func (d *SqlDb) GetAPITokensByPrefix(userID int, tokenPrefix string, tokenType db.APITokenType) (tokens []db.APIToken, err error) {
	err = validateAPIToken(tokenPrefix)
	if err != nil {
		return
	}
	query, args := tokenTypeFilter("select * from user__token where id like ? and user_id=?", []any{tokenPrefix + "%", userID}, tokenType)
	_, err = d.selectAll(&tokens, query, args...)
	return
}

// tokenTypeFilter adds the type condition to a user__token query unless the
// type is APITokenTypeAny.
func tokenTypeFilter(query string, args []any, tokenType db.APITokenType) (string, []any) {
	if tokenType == db.APITokenTypeAny {
		return query, args
	}
	return query + " and type=?", append(args, tokenType)
}

func (d *SqlDb) DeleteAPIToken(userID int, tokenID string) error {
	res, err := d.exec("delete from user__token where id=? and user_id=?", tokenID, userID)
	return requireDeletedRow(res, err)
}

func (d *SqlDb) GetSession(userID int, sessionID int) (session db.Session, err error) {
	err = d.selectOne(&session, "select * from session where id=? and user_id=? and expired=false", sessionID, userID)

	return
}

func (d *SqlDb) ExpireSession(userID int, sessionID int) error {
	res, err := d.exec("update session set expired=true where id=? and user_id=?", sessionID, userID)

	return validateMutationResult(res, err)
}

func (d *SqlDb) TouchSession(userID int, sessionID int) error {
	_, err := d.exec("update session set last_active=? where id=? and user_id=?", tz.Now(), sessionID, userID)

	return err
}

func (d *SqlDb) GetAPITokens(userID int, tokenType db.APITokenType) (tokens []db.APIToken, err error) {
	query, args := tokenTypeFilter("select * from user__token where user_id=?", []any{userID}, tokenType)
	_, err = d.selectAll(&tokens, d.PrepareQuery(query+" order by created desc"), args...)

	if errors.Is(err, sql.ErrNoRows) {
		err = db.ErrNotFound
	}

	return
}
