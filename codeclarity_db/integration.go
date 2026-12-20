package codeclarity

import (
	"github.com/google/uuid"
	"github.com/uptrace/bun"
)

type Integration struct {
	bun.BaseModel   `bun:"table:integration,alias:integration"`
	Id              uuid.UUID `bun:",pk,autoincrement,type:uuid,default:uuid_generate_v4()"`
	IntegrationType string    `bun:"integration_type"`
	// AccessTokenEncrypted is sealed for this row and field; see EncryptedSecret.
	AccessTokenEncrypted EncryptedSecret `bun:"access_token_encrypted,type:jsonb"`
	TokenType            string          `bun:"token_type"`
	Invalid              bool            `bun:"invalid"`
	AddedOn              string          `bun:"added_on"`
	AddedBy              string          `bun:"ownerId"`
	ServiceDomain        string          `bun:"service_domain"`
}

// EncryptedSecret is a secret the API stored encrypted. utility-boilerplates' SecretsCipher
// opens it, with the context naming its table, field and row: "integration.access_token:<id>".
type EncryptedSecret struct {
	KeyID      string `json:"keyId"`
	Nonce      string `json:"nonce"`
	Ciphertext string `json:"ciphertext"`
}
