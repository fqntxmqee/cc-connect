package council

import "strings"

const localSessionSep = "::cc:"

// IMSessionKey binds a cc-connect local session (s1, s2, …) to an llm-council IM session.
func IMSessionKey(platformSessionKey, localSessionID string) string {
	platformSessionKey = strings.TrimSpace(platformSessionKey)
	localSessionID = strings.TrimSpace(localSessionID)
	if platformSessionKey == "" || localSessionID == "" {
		return platformSessionKey
	}
	return platformSessionKey + localSessionSep + localSessionID
}
