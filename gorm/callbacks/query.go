package callbacks

import (
	"gorm.io/gorm"
)

func Query(db *gorm.DB) {
	if db.Error == nil {
		if db.Statement.Schema != nil && db.Statement.Schema.PrioritizedPrimaryField != nil {
			// If Joins and Limit are present, use a subquery to fetch IDs first to ensure correct pagination
			if len(db.Statement.Joins) > 0 && db.Statement.Limit != nil && *db.Statement.Limit > 0 {
				subQuery := db.Session(&gorm.Session{}).Select(db.Statement.Schema.PrioritizedPrimaryField.DBName)
				db.Statement.Where(db.Statement.Schema.PrioritizedPrimaryField.DBName+" IN (?)", subQuery)
				db.Statement.Limit = nil
			}
		}
		gorm.Query(db)
	}
}