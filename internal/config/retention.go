package config

var Archive struct {
	Retention int
}

func init() {
	load(&Archive)
}
