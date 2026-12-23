package keys

import (
	"crypto/sha256"
	"encoding/hex"
	"strings"
)

func DataKey(resource string) string {
	return keyPrefix + resource
}

func UserResource(id string) string {
	return "user:" + id
}

func EmailResource(email string) string {
	return "email:" + emailHash(email)
}

func UsernameResource(username string) string {
	return "username:" + shortHash(strings.ToLower(strings.TrimSpace(username)))
}

func SessionResource(id string) string {
	return "session:" + id
}

func SessionEpochResource(userID string) string {
	return "session_epoch:" + userID
}

func LockKey(resource string) string {
	return keyPrefix + lockSegment + resource
}

func MissKey(resource string) string {
	return keyPrefix + missSegment + resource
}

func FlightKey(kind, resource string) string {
	return keyPrefix + flightSegment + kind + ":" + resource
}

func RateLimitKey(identity, scope string) string {
	return keyPrefix + rateLimitSegment + identity + ":" + scope
}

func GeoIPResource(ip string) string {
	return geoIPSegment + ip
}

func SessionTouchResource(id string) string {
	return touchSegment + id
}

func emailHash(email string) string {
	return shortHash(strings.ToLower(strings.TrimSpace(email)))
}

func shortHash(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:hashLength/2])
}
