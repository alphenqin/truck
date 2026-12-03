package db

import (
	"errors"

	"gorm.io/gorm"
)

// ensureAssetCodeTypeIndex 将旧库的编号唯一约束升级为编号和类型的联合约束。
func ensureAssetCodeTypeIndex(database *gorm.DB) error {
	const legacyIndex = "uniq_asset_code"
	const typedIndex = "uniq_asset_code_type"

	var indexes []string
	readIndexes := func() error {
		indexes = nil
		return database.Raw(`
			SELECT DISTINCT INDEX_NAME
			FROM information_schema.STATISTICS
			WHERE TABLE_SCHEMA = DATABASE() AND TABLE_NAME = 'asset'
			  AND INDEX_NAME IN (?, ?)
		`, legacyIndex, typedIndex).Scan(&indexes).Error
	}
	if err := readIndexes(); err != nil {
		return err
	}

	var statement string
	switch len(indexes) {
	case 0:
		statement = "ALTER TABLE asset ADD UNIQUE KEY uniq_asset_code_type (asset_code, asset_type)"
	case 1:
		if indexes[0] == typedIndex {
			return nil
		}
		statement = "ALTER TABLE asset DROP INDEX uniq_asset_code, ADD UNIQUE KEY uniq_asset_code_type (asset_code, asset_type)"
	case 2:
		statement = "ALTER TABLE asset DROP INDEX uniq_asset_code"
	}
	if err := database.Exec(statement).Error; err != nil {
		// 多个服务实例同时启动时，另一实例可能已经完成升级。
		if readErr := readIndexes(); readErr != nil {
			return errors.Join(err, readErr)
		}
		if len(indexes) != 1 || indexes[0] != typedIndex {
			return err
		}
	}
	return nil
}
