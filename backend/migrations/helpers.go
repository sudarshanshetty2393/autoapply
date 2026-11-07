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

// execAll runs the statements in order and stops at the first error.
func execAll(tx *gorm.DB, statements ...string) error {
	for _, sql := range statements {
		if err := tx.Exec(sql).Error; err != nil {
			return err
		}
	}

	return nil
}
