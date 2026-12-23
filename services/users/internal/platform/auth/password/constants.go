package password

const MaxPasswordBytes = 1024

const (
	saltLength = 16
	keyLength  = 32

	maxMemory      = 64 * 1024
	maxIterations  = 10
	maxParallelism = 4
	maxSaltLength  = 64
	maxKeyLength   = 128
)
