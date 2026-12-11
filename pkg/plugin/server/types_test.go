package plugin

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNewProxyContentXForwardedFor(t *testing.T) {
	require := require.New(t)

	buf, err := json.Marshal(&NewProxyContent{XForwardedFor: "10.0.0.1, 203.0.113.7"})
	require.NoError(err)
	var got map[string]interface{}
	require.NoError(json.Unmarshal(buf, &got))
	require.Equal("10.0.0.1, 203.0.113.7", got["x_forwarded_for"])

	buf, err = json.Marshal(&NewProxyContent{})
	require.NoError(err)
	require.NotContains(string(buf), "x_forwarded_for")
}
