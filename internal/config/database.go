package config

var Database struct {
	DbPgHost string
	DbPgPort int
	DbPgName string
	DbPgUser string
	DbPgPass string
}

func init() {
	load(&Database)
}
