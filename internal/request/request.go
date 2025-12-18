package request

import (
	"io"
	"strings"
)

type Request struct {
	RequestLine RequestLine
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

const SEPARATOR = "\r\n"

func parseRequestLine(b string) (*RequestLine, string, error) {
    idx := strings.Index(b, SEPARATOR)
    if idx == -1 {
        return nil, b, nil
    }

    startLine := b[:idx]
    restOfMsg := b[idx + len(SEPARATOR):]

    parts := strings.Split(startLine, " ")
    if len(parts) != 3 {
        return nil, b, er
    }

} 

func RequestFromReader(reader io.Reader) (*Request, error) {
     
}
