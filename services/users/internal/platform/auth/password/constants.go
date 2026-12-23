package password

const MaxPasswordBytes = 1024

const (
	saltLength = 16
	keyLength  = 32

	// Verify bounds for stored-hash parameters. Boot config caps its
	// tunable cost at these same values so it cannot mint hashes that
	// Verify would reject.
	MaxMemoryKiB   = 64 * 1024
	MaxIterations  = 10
	MaxParallelism = 4
	maxSaltLength  = 64
	maxKeyLength   = 128
)
