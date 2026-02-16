package dependencies

var (
	BETA    = "beta"
	PROD    = "prod"
	SANDBOX = "sandbox"
	LOCAL   = "local"
)

type clientConfig struct {
	timeOut int
}

var clientConfigs = map[string]clientConfig{
	LOCAL: {10},
	BETA:  {10},
	PROD:  {10},
}
