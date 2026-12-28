// Copyright (c) 2026 HalKlein.
// SPDX-License-Identifier: MIT
//
// 作者：HalKlein
// 文件职责：TXT 编码识别、EPUB 文本提取和批量发现。

package library

import (
	"archive/zip"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"unicode"
	"unicode/utf16"
	"unicode/utf8"

	"golang.org/x/net/html"
	"golang.org/x/text/encoding/simplifiedchinese"
)

// MaxBookBytes 限制单个输入文件及 EPUB 累计解压内容，单位为字节。
const MaxBookBytes = 100 << 20

// ImportedBook 是导入阶段的中间结果；成功后交由 Store.Add 建立托管副本。
type ImportedBook struct {
	Title, Author, Format, Text, SourcePath string
	Cover                                   []byte
}

// Supported 按扩展名判断 TXT / EPUB，不区分大小写，不读取文件内容。
func Supported(path string) bool {
	extension := strings.ToLower(filepath.Ext(path))
	return extension == ".txt" || extension == ".epub"
}

// Discover 扫描输入文件及目录中的书籍，递归遍历子目录，不递归跟随目录符号链接。
// 扫描可通过 ctx 取消；返回已发现的路径及各项错误，单个目录失败不丢弃其他结果。
func Discover(ctx context.Context, paths []string) ([]string, []error) {
	seen := map[string]bool{}
	var found []string
	var failures []error
	add := func(p string) {
		p, err := filepath.Abs(p)
		if err != nil {
			failures = append(failures, err)
			return
		}
		key := strings.ToLower(filepath.Clean(p))
		if Supported(p) && !seen[key] {
			seen[key] = true
			found = append(found, p)
		}
	}
	for _, p := range paths {
		if err := ctx.Err(); err != nil {
			return found, append(failures, err)
		}
		info, err := os.Stat(p)
		if err != nil {
			failures = append(failures, err)
			continue
		}
		if !info.IsDir() {
			add(p)
			continue
		}
		err = filepath.WalkDir(p, func(name string, entry os.DirEntry, e error) error {
			if err := ctx.Err(); err != nil {
				return err
			}
			if e != nil {
				failures = append(failures, e)
				return nil
			}
			if !entry.IsDir() && entry.Type()&os.ModeSymlink == 0 {
				add(name)
			}
			return nil
		})
		if err != nil {
			failures = append(failures, err)
		}
	}
	sort.Strings(found)
	return found, failures
}

// Import 将一个 TXT / EPUB 文件解析为规范化正文，不修改输入文件。
// 超大文件、不可读内容或加密正文会返回错误，由批量导入界面逐项展示。
func Import(filename string) (ImportedBook, error) {
	absolute, err := filepath.Abs(filename)
	if err != nil {
		return ImportedBook{}, err
	}
	f, err := os.Open(absolute)
	if err != nil {
		return ImportedBook{}, err
	}
	defer f.Close()
	info, err := f.Stat()
	if err != nil {
		return ImportedBook{}, err
	}
	if !info.Mode().IsRegular() {
		return ImportedBook{}, errors.New("not a regular file")
	}
	if info.Size() > MaxBookBytes {
		return ImportedBook{}, errors.New("file exceeds 100 MB")
	}
	book := ImportedBook{Title: strings.TrimSuffix(filepath.Base(filename), filepath.Ext(filename)), Author: "", SourcePath: absolute}
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".txt":
		b, e := io.ReadAll(io.LimitReader(f, MaxBookBytes+1))
		if e != nil {
			return book, e
		}
		if len(b) > MaxBookBytes {
			return book, errors.New("file exceeds 100 MB")
		}
		book.Text, err = decodeText(b)
		if err == nil {
			// 趁空行和行首缩进尚未被 Normalize 抹除，先把硬换行续行拼回自然段。
			book.Text = reflowParagraphs(book.Text)
		}
		book.Format = "TXT"
	case ".epub":
		book, err = readEPUB(f, info.Size(), book)
	default:
		return book, errors.New("only TXT and EPUB files are supported")
	}
	if err != nil {
		return book, err
	}
	book.Text = Normalize(book.Text)
	if book.Text == "" {
		return book, errors.New("no readable text; DRM and scanned books are unsupported")
	}
	return book, nil
}

// decodeText 优先识别 BOM，再验证 UTF-8，最后尝试兼容 GBK 的 GB18030。
// UTF-32 的 BOM 必须先于 UTF-16 判断，因为二者的小端前缀相同。
func decodeText(b []byte) (string, error) {
	switch {
	case bytes.HasPrefix(b, []byte{0xff, 0xfe, 0, 0}):
		return decodeUTF32(b[4:], binary.LittleEndian)
	case bytes.HasPrefix(b, []byte{0, 0, 0xfe, 0xff}):
		return decodeUTF32(b[4:], binary.BigEndian)
	case bytes.HasPrefix(b, []byte{0xff, 0xfe}):
		return decodeUTF16(b[2:], binary.LittleEndian)
	case bytes.HasPrefix(b, []byte{0xfe, 0xff}):
		return decodeUTF16(b[2:], binary.BigEndian)
	case utf8.Valid(b):
		return strings.TrimPrefix(string(b), "\ufeff"), nil
	default:
		decoded, err := simplifiedchinese.GB18030.NewDecoder().Bytes(b)
		return string(decoded), err
	}
}
func decodeUTF16(b []byte, order binary.ByteOrder) (string, error) {
	if len(b)%2 != 0 {
		return "", errors.New("truncated UTF-16")
	}
	units := make([]uint16, len(b)/2)
	for i := range units {
		units[i] = order.Uint16(b[i*2:])
	}
	return string(utf16.Decode(units)), nil
}
func decodeUTF32(b []byte, order binary.ByteOrder) (string, error) {
	if len(b)%4 != 0 {
		return "", errors.New("truncated UTF-32")
	}
	var out strings.Builder
	for i := 0; i < len(b); i += 4 {
		r := rune(order.Uint32(b[i:]))
		if !utf8.ValidRune(r) {
			return "", errors.New("invalid UTF-32 character")
		}
		out.WriteRune(r)
	}
	return out.String(), nil
}

// Normalize 统一换行、删除 NUL 和空行，并将行内连续空白折叠为一个空格。
// 去重与阅读位置均基于此结果；后续读取不应再次使用其他规则改写正文。
func Normalize(s string) string {
	s = strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\r", "\n")
	var lines []string
	for _, line := range strings.Split(s, "\n") {
		var b strings.Builder
		space := false
		for _, r := range line {
			if r == 0 {
				continue
			}
			if unicode.IsSpace(r) {
				space = true
				continue
			}
			if space && b.Len() > 0 {
				b.WriteByte(' ')
			}
			b.WriteRune(r)
			space = false
		}
		if b.Len() > 0 {
			lines = append(lines, b.String())
		}
	}
	return strings.Join(lines, "\n")
}

// packageDoc 只解析 OPF 中所需的元数据、资源清单及阅读顺序。
type packageDoc struct {
	Metadata struct {
		Title   string `xml:"title"`
		Creator string `xml:"creator"`
		Meta    []struct {
			Name    string `xml:"name,attr"`
			Content string `xml:"content,attr"`
		} `xml:"meta"`
	} `xml:"metadata"`
	Manifest struct {
		Items []struct {
			ID         string `xml:"id,attr"`
			Href       string `xml:"href,attr"`
			Media      string `xml:"media-type,attr"`
			Properties string `xml:"properties,attr"`
		} `xml:"item"`
	} `xml:"manifest"`
	Spine struct {
		Items []struct {
			ID     string `xml:"idref,attr"`
			Linear string `xml:"linear,attr"`
		} `xml:"itemref"`
	} `xml:"spine"`
}

// readEPUB 直接读取 ZIP 内的条目，按 OPF spine 顺序提取正文，不解压到磁盘。
func readEPUB(r io.ReaderAt, size int64, book ImportedBook) (ImportedBook, error) {
	z, err := zip.NewReader(r, size)
	if err != nil {
		return book, err
	}
	entries := map[string]*zip.File{}
	var total uint64
	for _, f := range z.File {
		if f.UncompressedSize64 > MaxBookBytes || total > MaxBookBytes-f.UncompressedSize64 {
			return book, errors.New("EPUB uncompressed data exceeds 100 MB")
		}
		total += f.UncompressedSize64
		entries[strings.ToLower(f.Name)] = f
	}
	// ZIP 声明的尺寸和实际读取量分别校验，防止伪造尺寸绕过内存上限。
	var consumed int64
	read := func(name string) ([]byte, error) {
		entry := entries[strings.ToLower(name)]
		if entry == nil {
			return nil, fmt.Errorf("missing EPUB entry: %s", name)
		}
		stream, e := entry.Open()
		if e != nil {
			return nil, e
		}
		defer stream.Close()
		b, e := io.ReadAll(io.LimitReader(stream, int64(MaxBookBytes)-consumed+1))
		consumed += int64(len(b))
		if consumed > MaxBookBytes {
			return nil, errors.New("EPUB content exceeds 100 MB")
		}
		return b, e
	}
	if entries["meta-inf/encryption.xml"] != nil {
		b, e := read("META-INF/encryption.xml")
		if e != nil {
			return book, e
		}
		decoder := xml.NewDecoder(bytes.NewReader(b))
		for {
			token, e := decoder.Token()
			if e == io.EOF {
				break
			}
			if e != nil {
				return book, e
			}
			if start, ok := token.(xml.StartElement); ok && start.Name.Local == "CipherReference" {
				for _, a := range start.Attr {
					if a.Name.Local == "URI" {
						extension := strings.ToLower(path.Ext(a.Value))
						if extension == ".html" || extension == ".xhtml" || extension == ".htm" {
							return book, errors.New("EPUB text is DRM encrypted")
						}
					}
				}
			}
		}
	}
	b, err := read("META-INF/container.xml")
	if err != nil {
		return book, err
	}
	var container struct {
		Roots []struct {
			Path string `xml:"full-path,attr"`
		} `xml:"rootfiles>rootfile"`
	}
	if err = xml.Unmarshal(b, &container); err != nil {
		return book, err
	}
	if len(container.Roots) == 0 {
		return book, errors.New("EPUB package document is missing")
	}
	opf := container.Roots[0].Path
	if !safeEntry(opf) {
		return book, errors.New("invalid EPUB package path")
	}
	b, err = read(opf)
	if err != nil {
		return book, err
	}
	var doc packageDoc
	if err = xml.Unmarshal(b, &doc); err != nil {
		return book, err
	}
	if t := strings.TrimSpace(doc.Metadata.Title); t != "" {
		book.Title = t
	}
	book.Author = strings.TrimSpace(doc.Metadata.Creator)
	book.Format = "EPUB"
	// EPUB 资源使用相对 OPF 的 ZIP 路径；不访问网络或宿主机文件系统。
	resolve := func(href string) (string, error) {
		u, e := url.Parse(href)
		if e != nil || u.IsAbs() || u.Host != "" || strings.HasPrefix(href, "//") {
			return "", errors.New("external EPUB resources are unsupported")
		}
		name, e := url.PathUnescape(u.Path)
		if e != nil {
			return "", e
		}
		name = path.Clean(path.Join(path.Dir(opf), name))
		if !safeEntry(name) {
			return "", errors.New("unsafe EPUB entry path")
		}
		return name, nil
	}
	index := map[string]int{}
	coverID := ""
	for _, m := range doc.Metadata.Meta {
		if m.Name == "cover" {
			coverID = m.Content
		}
	}
	for i, item := range doc.Manifest.Items {
		index[item.ID] = i
		if strings.Contains(" "+item.Properties+" ", " cover-image ") {
			coverID = item.ID
		}
	}
	if i, ok := index[coverID]; ok && coverID != "" {
		if name, e := resolve(doc.Manifest.Items[i].Href); e == nil {
			if entry := entries[strings.ToLower(name)]; entry != nil && entry.UncompressedSize64 <= 5<<20 {
				book.Cover, _ = read(name)
			}
		}
	}
	// 章节顺序由 spine 决定，不能使用 ZIP 条目或 manifest 的排列顺序。
	var text strings.Builder
	for _, ref := range doc.Spine.Items {
		if ref.Linear == "no" {
			continue
		}
		i, ok := index[ref.ID]
		if !ok {
			continue
		}
		item := doc.Manifest.Items[i]
		if !strings.Contains(item.Media, "html") {
			continue
		}
		name, e := resolve(item.Href)
		if e != nil {
			return book, e
		}
		b, e := read(name)
		if e != nil {
			return book, e
		}
		chapter, e := htmlText(b)
		if e != nil {
			return book, e
		}
		text.WriteString(chapter)
		text.WriteByte('\n')
	}
	book.Text = text.String()
	return book, nil
}

// safeEntry 拒绝绝对路径、盘符和越过归档根目录的路径。
func safeEntry(name string) bool {
	return name != "" && !strings.Contains(name, "\\") && !strings.HasPrefix(name, "/") && name != ".." && !strings.HasPrefix(path.Clean(name), "../") && !strings.Contains(name, ":")
}

// htmlText 提取可阅读文本，跳过脚本、样式和文档头，并为块级元素补换行。
func htmlText(b []byte) (string, error) {
	doc, err := html.Parse(bytes.NewReader(b))
	if err != nil {
		return "", err
	}
	var out strings.Builder
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode {
			switch strings.ToLower(n.Data) {
			case "script", "style", "head", "svg", "noscript":
				return
			case "p", "div", "section", "article", "h1", "h2", "h3", "h4", "li", "br", "tr":
				out.WriteByte('\n')
			}
		}
		if n.Type == html.TextNode {
			out.WriteString(n.Data)
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			walk(child)
		}
		if n.Type == html.ElementNode {
			switch n.Data {
			case "p", "div", "section", "article", "h1", "h2", "h3", "h4", "li", "tr":
				out.WriteByte('\n')
			}
		}
	}
	walk(doc)
	return out.String(), nil
}
