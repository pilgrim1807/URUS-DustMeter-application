package dpkg

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"net/textproto"
	"strings"
)

// Lex provides lexically unmarshaled data from the input in debian control file format
// which is actually RFC822
func Lex(in []byte) (out []map[string]string, err error) {
	paragraphs := splitParagraphs(in)

	for _, paragraph := range paragraphs {
		p, err := handleParagraph([]byte(paragraph))
		if err != nil {
			return nil, err
		}

		out = append(out, p)
	}
	return
}

func splitParagraphs(in []byte) (out []string) {
	ps := strings.Split(string(in), "\n\n")

	skip := map[string]struct{}{
		"":     struct{}{},
		"\n":   struct{}{},
		"\r\n": struct{}{},
	}

	for _, p := range ps {
		if _, ok := skip[p]; !ok {
			out = append(out, strings.TrimSpace(p))
		}
	}
	return
}

func handleParagraph(in []byte) (map[string]string, error) {
	tp := textproto.NewReader(bufio.NewReader(bytes.NewReader(in)))

	out := make(map[string]string)
	for {
		line, err := tp.ReadContinuedLine()
		if err != nil {
			if err != io.EOF {
				return nil, err
			}
		}
		if line == "" {
			break
		}

		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			return nil, errors.New("unexpected line found")
		}

		key := strings.TrimSpace(parts[0])
		value := strings.TrimSpace(parts[1])

		out[key] = value
	}
	return out, nil
}
