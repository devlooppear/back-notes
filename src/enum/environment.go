package enum

type Environment string

const (
	Local      Environment = "LOCAL"
	Develop    Environment = "DEVELOP"
	Homolog    Environment = "HOMOLOG"
	Production Environment = "PRODUCTION"
)
