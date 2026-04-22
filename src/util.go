package scanner

import (
	"bytes"
	"io"
	"os"
)

func ErrString(err error) string {
	if err == nil {
		return ""
	}
	return err.Error()
}

func CaptureOutput(fn func()) string {
	oldStdout := os.Stdout

	reader, writer, err := os.Pipe()
	if err != nil {
		return ""
	}

	os.Stdout = writer
	fn()
	_ = writer.Close()
	os.Stdout = oldStdout

	var buffer bytes.Buffer
	_, _ = io.Copy(&buffer, reader)
	_ = reader.Close()

	return buffer.String()
}
