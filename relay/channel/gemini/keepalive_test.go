package gemini

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/relay/helper"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

func TestGeminiKeepAliveFrameWriter(t *testing.T) {
	recorder := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(recorder)
	c.Request = httptest.NewRequest(http.MethodPost, "/v1beta/models/gemini-test:streamGenerateContent?alt=sse", nil)
	useGeminiKeepAliveFrame(c)

	// A retry starts another relay keep-alive on top of the wrapper; the
	// wrapper is found through Unwrap and not added a second time.
	stop := helper.StartStreamKeepAlive(c, time.Hour)
	stop()
	useGeminiKeepAliveFrame(c)
	require.Equal(t, 1, countKeepAliveFrameWriters(c.Writer))

	require.NoError(t, helper.PingData(c))
	_, err := c.Writer.WriteString(sseCommentPing)
	require.NoError(t, err)
	require.NoError(t, helper.StringData(c, `{"candidates":[]}`))
	require.Equal(t, "\n\n\n\ndata: {\"candidates\":[]}\n\n", recorder.Body.String())
}

func countKeepAliveFrameWriters(writer http.ResponseWriter) int {
	count := 0
	for writer != nil {
		if _, ok := writer.(*keepAliveFrameWriter); ok {
			count++
		}
		unwrapper, ok := writer.(interface{ Unwrap() http.ResponseWriter })
		if !ok {
			break
		}
		writer = unwrapper.Unwrap()
	}
	return count
}
