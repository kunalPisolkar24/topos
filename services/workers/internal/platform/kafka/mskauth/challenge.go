package mskauth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/url"
	"strings"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
)

func buildChallenge(credentials aws.Credentials, host string, region string, timestamp time.Time, userAgent string) []byte {
	stamp := timestamp.Format("20060102T150405Z")
	date := stamp[:8]
	scope := date + "/" + region + "/" + iamService + "/aws4_request"

	values := make(url.Values)
	values.Set("Action", iamService+":Connect")
	values.Set("X-Amz-Algorithm", "AWS4-HMAC-SHA256")
	values.Set("X-Amz-Credential", credentials.AccessKeyID+"/"+scope)
	values.Set("X-Amz-Date", stamp)
	values.Set("X-Amz-Expires", challengeExpires)
	values.Set("X-Amz-SignedHeaders", "host")
	if credentials.SessionToken != "" {
		values.Set("X-Amz-Security-Token", credentials.SessionToken)
	}

	query := strings.ReplaceAll(values.Encode(), "+", "%20")
	canonical := canonicalRequest(host, query)
	signature := sign(credentials.SecretAccessKey, region, date, stringToSign(stamp, scope, canonical))
	values.Set("X-Amz-Signature", signature)

	keyvals := make(map[string]string, len(values)+3)
	for key, vals := range values {
		keyvals[strings.ToLower(key)] = vals[0]
	}
	keyvals["host"] = host
	keyvals["version"] = challengeVersion
	keyvals["user-agent"] = userAgent

	challenge, _ := json.Marshal(keyvals)
	return challenge
}

func canonicalRequest(host string, query string) []byte {
	canonical := make([]byte, 0, 200)
	canonical = append(canonical, "GET\n"...)
	canonical = append(canonical, "/\n"...)
	canonical = append(canonical, query...)
	canonical = append(canonical, '\n')
	canonical = append(canonical, "host:"...)
	canonical = append(canonical, host...)
	canonical = append(canonical, "\n\nhost\n"...)
	canonical = append(canonical, emptyBodyHash...)
	return canonical
}

func stringToSign(timestamp string, scope string, canonical []byte) []byte {
	canonicalHash := sha256.Sum256(canonical)
	toSign := make([]byte, 0, 512)
	toSign = append(toSign, "AWS4-HMAC-SHA256\n"...)
	toSign = append(toSign, timestamp...)
	toSign = append(toSign, '\n')
	toSign = append(toSign, scope...)
	toSign = append(toSign, '\n')
	hexHash := make([]byte, 64)
	hex.Encode(hexHash, canonicalHash[:])
	toSign = append(toSign, hexHash...)
	return toSign
}

func sign(secret string, region string, date string, stringToSign []byte) string {
	key := make([]byte, 0, 100)
	key = append(key, "AWS4"...)
	key = append(key, secret...)

	key = hmacSHA256(key, []byte(date))
	key = hmacSHA256(key, []byte(region))
	key = hmacSHA256(key, []byte(iamService))
	key = hmacSHA256(key, []byte("aws4_request"))
	return hex.EncodeToString(hmacSHA256(key, stringToSign))
}

func hmacSHA256(key []byte, data []byte) []byte {
	mac := hmac.New(sha256.New, key)
	mac.Write(data)
	return mac.Sum(nil)
}
