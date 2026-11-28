package gemini

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// sseCommentPing is the keep-alive frame that helper.PingData writes.
const sseCommentPing = ": PING\n\n"

// emptySSEFrame is the keep-alive frame sent to native Gemini clients instead.
const emptySSEFrame = "\n\n"

// keepAliveFrameWriter rewrites the shared SSE keep-alive for native Gemini
// stream clients. Google's GenAI SDKs fail on SSE comment lines (go-genai
// returns "invalid stream chunk", python-genai parses the line as JSON) but
// skip blank lines, so each ": PING\n\n" write becomes an empty frame. The
// empty frame still commits the response headers and resets client idle
// timers. Only a write that is exactly the ping frame is rewritten; stream
// data passes through unchanged.
type keepAliveFrameWriter struct {
	gin.ResponseWriter
}

// useGeminiKeepAliveFrame wraps c.Writer once per request. A retry finds the
// wrapper already on the writer chain and leaves it in place.
func useGeminiKeepAliveFrame(c *gin.Context) {
	var writer http.ResponseWriter = c.Writer
	for writer != nil {
		if _, ok := writer.(*keepAliveFrameWriter); ok {
			return
		}
		unwrapper, ok := writer.(interface{ Unwrap() http.ResponseWriter })
		if !ok {
			break
		}
		writer = unwrapper.Unwrap()
	}
	c.Writer = &keepAliveFrameWriter{ResponseWriter: c.Writer}
}

// Unwrap lets http.ResponseController and the relay keep-alive find the
// writers underneath.
func (writer *keepAliveFrameWriter) Unwrap() http.ResponseWriter {
	return writer.ResponseWriter
}

func (writer *keepAliveFrameWriter) Write(data []byte) (int, error) {
	if string(data) == sseCommentPing {
		if _, err := writer.ResponseWriter.WriteString(emptySSEFrame); err != nil {
			return 0, err
		}
		return len(data), nil
	}
	return writer.ResponseWriter.Write(data)
}

func (writer *keepAliveFrameWriter) WriteString(data string) (int, error) {
	if data == sseCommentPing {
		if _, err := writer.ResponseWriter.WriteString(emptySSEFrame); err != nil {
			return 0, err
		}
		return len(data), nil
	}
	return writer.ResponseWriter.WriteString(data)
}
