package vuln

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"strings"
)

// remoteZip reads parts of a zip archive over HTTP. Ubuntu's export is a gigabyte, of which a day changes a few percent, and
// the api's pod has neither the memory nor the disk to hold it. The archive's directory is at its end and has a checksum per
// entry, so with range requests the directory says what changed and only that is fetched.
type remoteZip struct {
	ctx       context.Context
	client    *http.Client
	url       string
	userAgent string
	// etag pins the file: the parts of two different ones do not fit together.
	etag string
	size int64

	block  []byte // the last piece read, and where it starts
	blockN int64

	// While probing, a read is not served but noted: see offsetOf.
	probing bool
	probed  int64
}

const (
	// directoryBlock is read at a time while the directory is parsed.
	directoryBlock = 1 << 20
	// spanBytes bounds what one request for entries fetches, and spanGap how much unneeded data between two entries is
	// cheaper to read than another request.
	spanBytes = 8 << 20
	spanGap   = 128 << 10
	// maxWholeArchive is what is read into memory from a server that cannot serve parts.
	maxWholeArchive = 64 << 20
)

var errArchiveChanged = errors.New("the archive changed while it was read")

// openRemoteZip asks for the archive and reads its directory.
func openRemoteZip(ctx context.Context, client *http.Client, url, userAgent string) (*remoteZip, *zip.Reader, error) {
	z := &remoteZip{ctx: ctx, client: client, url: url, userAgent: userAgent}
	resp, err := z.get("bytes=0-0")
	if err != nil {
		return nil, nil, err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusPartialContent:
		_, total, ok := strings.Cut(resp.Header.Get("Content-Range"), "/")
		if z.size, err = strconv.ParseInt(total, 10, 64); !ok || err != nil || z.size <= 0 {
			return nil, nil, fmt.Errorf("unusable Content-Range %q", resp.Header.Get("Content-Range"))
		}
		z.etag = resp.Header.Get("ETag")
	case http.StatusOK: // no ranges: a small file can still be read at once
		if z.block, err = io.ReadAll(&cappedReader{r: resp.Body, left: maxWholeArchive}); err != nil {
			if errors.Is(err, errTooLarge) {
				err = fmt.Errorf("the archive is larger than %d MiB and the server does not support range requests, which a mirror has to", maxWholeArchive>>20)
			}
			return nil, nil, err
		}
		z.size = int64(len(z.block))
	case http.StatusNotFound:
		return nil, nil, ErrNoSuchEcosystem
	default:
		return nil, nil, fmt.Errorf("HTTP %s", resp.Status)
	}
	if z.size > MaxArchiveBytes {
		return nil, nil, fmt.Errorf("the archive has %d bytes, more than openlog accepts", z.size)
	}
	r, err := zip.NewReader(z, z.size)
	if err != nil {
		return nil, nil, fmt.Errorf("not a zip archive: %w", err)
	}
	return z, r, nil
}

func (z *remoteZip) get(byteRange string) (*http.Response, error) {
	req, err := http.NewRequestWithContext(z.ctx, http.MethodGet, z.url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", z.userAgent)
	req.Header.Set("Range", byteRange)
	if z.etag != "" {
		req.Header.Set("If-Match", z.etag)
	}
	return z.client.Do(req)
}

// fetch makes [off, off+n) the current block.
func (z *remoteZip) fetch(off, n int64) error {
	n = min(n, z.size-off)
	resp, err := z.get(fmt.Sprintf("bytes=%d-%d", off, off+n-1))
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusPartialContent:
	case http.StatusOK, http.StatusPreconditionFailed: // the whole of another file, or a refusal to mix the two
		return errArchiveChanged
	default:
		return fmt.Errorf("HTTP %s", resp.Status)
	}
	if etag := resp.Header.Get("ETag"); etag != z.etag { // a mirror that ignores If-Match
		return errArchiveChanged
	}
	block := make([]byte, n)
	if _, err := io.ReadFull(resp.Body, block); err != nil {
		return err
	}
	z.block, z.blockN = block, off
	return nil
}

// ReadAt implements io.ReaderAt from the current block, and fetches the next one when it is not in there.
func (z *remoteZip) ReadAt(p []byte, off int64) (int, error) {
	if z.probing {
		z.probed = off
		return 0, errProbe
	}
	if off < 0 || off >= z.size {
		return 0, io.EOF
	}
	read := 0
	for read < len(p) && off < z.size {
		if off < z.blockN || off >= z.blockN+int64(len(z.block)) {
			start := off
			if z.size-off < directoryBlock { // the directory is looked for from the end
				start = max(0, z.size-directoryBlock)
			}
			if err := z.fetch(start, directoryBlock); err != nil {
				return read, err
			}
		}
		n := copy(p[read:], z.block[off-z.blockN:])
		read += n
		off += int64(n)
	}
	if read < len(p) {
		return read, io.EOF
	}
	return read, nil
}

var errProbe = errors.New("probe")

// offsetOf is where an entry starts. The directory says so and archive/zip keeps it to itself, but the first thing DataOffset
// reads is the entry's header, at exactly that place.
func (z *remoteZip) offsetOf(f *zip.File) int64 {
	z.probing = true
	defer func() { z.probing = false }()
	_, _ = f.DataOffset()
	return z.probed
}

// entries calls fn with the content of each file, in the order they are stored. Files next to each other share a request.
func (z *remoteZip) entries(files []*zip.File, fn func(f *zip.File, body []byte) error) error {
	type at struct {
		f          *zip.File
		start, end int64
	}
	list := make([]at, 0, len(files))
	// An entry's header repeats the name and at most a short extra field, so a margin is enough to have all of it in the block.
	const header = 30 + 512
	for _, f := range files {
		off := z.offsetOf(f)
		list = append(list, at{f, off, min(z.size, off+header+int64(len(f.Name))+int64(f.CompressedSize64))})
	}
	sort.Slice(list, func(i, j int) bool { return list[i].start < list[j].start })
	for i := 0; i < len(list); {
		j, end := i+1, list[i].end
		for j < len(list) && list[j].start-end <= spanGap && list[j].end-list[i].start <= spanBytes {
			end = max(end, list[j].end)
			j++
		}
		if start := list[i].start; start < z.blockN || end > z.blockN+int64(len(z.block)) {
			if err := z.fetch(start, end-start); err != nil {
				return err
			}
		}
		for ; i < j; i++ {
			body, err := readEntry(list[i].f)
			if errors.Is(err, errArchiveChanged) || z.ctx.Err() != nil {
				return errors.Join(err, z.ctx.Err())
			}
			if err != nil {
				body = nil // one broken entry does not cost the others
			}
			if err := fn(list[i].f, body); err != nil {
				return err
			}
		}
	}
	return nil
}

func readEntry(f *zip.File) ([]byte, error) {
	rc, err := f.Open()
	if err != nil {
		return nil, err
	}
	defer rc.Close()
	return io.ReadAll(&cappedReader{r: rc, left: maxRecordBytes})
}
