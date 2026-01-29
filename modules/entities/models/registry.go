package models

func GetModelsToMigrate() []interface{} {
	return []interface{}{
		&Users{},
		&Companies{},
		&Departments{},
		&Sections{},
		&Positions{},
	}
}
