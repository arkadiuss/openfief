package postgres

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"

	"github.com/arkadiuss/openfief/internal/fiefs"
	"github.com/arkadiuss/openfief/internal/fiefs/app"
)

// queueRevocation queues the owner's signature of c, if it revokes the fief.
func queueRevocation(b *pgx.Batch, c *app.Change) {
	if c.Revocation == nil {
		return
	}
	s := &c.Revocation.Signature
	b.Queue(`
		INSERT INTO fiefs.revocation_signature
			(fief_id, session_id, origin, expires_at, nonce, credential_id, public_key, authenticator_data, client_data_json, signature)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
		string(c.Revocation.Fief), string(s.Session), s.Origin, s.ExpiresAt, []byte(s.Nonce), []byte(s.CredentialID), []byte(s.PublicKey),
		[]byte(s.AuthenticatorData), []byte(s.ClientDataJSON), []byte(s.Assertion))
}

// SignedRevocation reads the owner's signature of the fief's revocation, to verify it again.
func (s *Store) SignedRevocation(ctx context.Context, id fiefs.ID) (app.SignedRevocation, error) {
	out := app.SignedRevocation{Fief: id}
	sig := &out.Signature
	err := s.db.QueryRow(ctx, `
		SELECT session_id, origin, expires_at, nonce, credential_id, public_key, authenticator_data, client_data_json, signature
		FROM fiefs.revocation_signature WHERE fief_id = $1`, string(id)).
		Scan(&sig.Session, &sig.Origin, &sig.ExpiresAt, (*[]byte)(&sig.Nonce), (*[]byte)(&sig.CredentialID), (*[]byte)(&sig.PublicKey),
			(*[]byte)(&sig.AuthenticatorData), (*[]byte)(&sig.ClientDataJSON), (*[]byte)(&sig.Assertion))
	if err != nil {
		return app.SignedRevocation{}, fmt.Errorf("reading the revocation's signature: %w", err)
	}
	sig.ExpiresAt = sig.ExpiresAt.UTC()
	return out, nil
}
