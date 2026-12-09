package archive

import (
	"bytes"
	"context"
	"io"
	"os"
	"os/exec"
	"time"
)

const prefixLen = 512

// Detect identifies the archive format of the file at path. Content is
// checked first; the extension is a fallback. ok is false for non-archives.
func (r *Registry) Detect(path string) (f Format, ok bool) {
	head, err := readPrefix(path)
	if err != nil {
		return "", false
	}
	extFmt, extOK := FormatFromName(path)

	switch {
	case bytes.HasPrefix(head, []byte("PK\x03\x04")), bytes.HasPrefix(head, []byte("PK\x05\x06")):
		return Zip, true
	case bytes.HasPrefix(head, []byte{0x37, 0x7a, 0xbc, 0xaf, 0x27, 0x1c}):
		return SevenZ, true
	case bytes.HasPrefix(head, []byte("Rar!\x1a\x07")):
		return Rar, true
	case isTar(head):
		return Tar, true
	}

	var stream Format
	switch {
	case bytes.HasPrefix(head, []byte{0x1f, 0x8b}):
		stream = Gz
	case bytes.HasPrefix(head, []byte("BZh")):
		stream = Bz2
	case bytes.HasPrefix(head, []byte{0xfd, '7', 'z', 'X', 'Z', 0x00}):
		stream = Xz
	case bytes.HasPrefix(head, []byte{0x28, 0xb5, 0x2f, 0xfd}):
		stream = Zst
	}
	if stream != "" {
		return r.classifyStream(path, stream, extFmt, extOK), true
	}

	// Content is inconclusive: trust a plain .tar extension only.
	if extOK && extFmt == Tar {
		return Tar, true
	}
	return "", false
}

// classifyStream decides whether a compressed stream wraps a tar archive.
func (r *Registry) classifyStream(path string, stream, extFmt Format, extOK bool) Format {
	tarVariant := map[Format]Format{Gz: TarGz, Bz2: TarBz2, Xz: TarXz, Zst: TarZst}[stream]
	tool := stream.Compressor()
	if r.Finder.Has(tool) {
		if inner, err := decompressPrefix(tool, path); err == nil && len(inner) > 0 {
			if isTar(inner) {
				return tarVariant
			}
			return stream
		}
	}
	// Decompressor unavailable or failed: fall back to the extension.
	if extOK && extFmt == tarVariant {
		return tarVariant
	}
	return stream
}

func isTar(b []byte) bool {
	return len(b) >= 262 && bytes.Equal(b[257:262], []byte("ustar"))
}

func readPrefix(path string) ([]byte, error) {
	fh, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer fh.Close()
	st, err := fh.Stat()
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() {
		return nil, os.ErrInvalid
	}
	buf := make([]byte, prefixLen)
	n, err := io.ReadFull(fh, buf)
	if err != nil && err != io.ErrUnexpectedEOF && err != io.EOF {
		return nil, err
	}
	return buf[:n], nil
}

// decompressPrefix reads the first bytes of the decompressed stream.
func decompressPrefix(tool, path string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, tool, "-dc", "--", path)
	out, err := cmd.StdoutPipe()
	if err != nil {
		return nil, err
	}
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	buf := make([]byte, prefixLen)
	n, _ := io.ReadFull(out, buf)
	cancel()
	_ = cmd.Wait()
	return buf[:n], nil
}
