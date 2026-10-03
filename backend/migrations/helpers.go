package migrations

import (
	"fmt"

	"gorm.io/gorm"
)

// addUserForeignKey links table.user_id to users.id; rows go away with their user.
func addUserForeignKey(tx *gorm.DB, table string) error {
	return tx.Exec(fmt.Sprintf(
		"ALTER TABLE %s ADD CONSTRAINT fk_%s_user FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE",
		table, table)).Error
}
