package device

import (
	"strings"

	"github.com/mileusna/useragent"
)

func Describe(raw string) Description {
	if strings.TrimSpace(raw) == "" {
		return Description{DeviceType: "unknown"}
	}
	ua := useragent.Parse(raw)
	if ua.IsUnknown() {
		return Description{DeviceType: "unknown"}
	}
	return Description{
		Browser:    ua.Name,
		Version:    ua.Version,
		OS:         ua.OS,
		DeviceType: deviceType(ua),
	}
}

func deviceType(ua useragent.UserAgent) string {
	switch {
	case ua.Bot:
		return "bot"
	case ua.Tablet:
		return "tablet"
	case ua.Mobile:
		return "mobile"
	case ua.Desktop:
		return "desktop"
	default:
		return "unknown"
	}
}
