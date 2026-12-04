// Copyright (c) 2026 HalKlein.
// SPDX-License-Identifier: MIT
//
// 作者：HalKlein
// 文件职责：托管书籍、封面和书架索引的本地保存。

package library

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"sync"
	"time"
	"unicode/utf8"
)

// diskState 是 state.json 的磁盘格式；Schema 用于拒绝不兼容的新版本索引。
type diskState struct {
	Schema   int      `json:"schema"`
	Settings Settings `json:"settings"`
	Books    []Book   `json:"books"`
}

// Store 管理书架索引及托管文件。索引读写受 mu 保护，可供后台导入使用。
// 该锁只约束当前进程；同一书架目录的进程互斥由程序入口负责。
type Store struct {
	Root    string
	Warning string
	mu      sync.RWMutex
	data    diskState
}

// Open 加载指定书架；root 为空时使用本地用户数据目录下的 Leafhush 文件夹。
// 损坏的 JSON 会先备份再恢复默认值，备份失败时返回错误，避免覆盖原索引。
func Open(root string) (*Store, error) {
	if root == "" {
		root = os.Getenv("LOCALAPPDATA")
		if root == "" {
			var err error
			root, err = os.UserConfigDir()
			if err != nil {
				return nil, err
			}
		}
		root = filepath.Join(root, "Leafhush")
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	for _, folder := range []string{"books", "covers"} {
		if err = os.MkdirAll(filepath.Join(root, folder), 0700); err != nil {
			return nil, err
		}
	}
	s := &Store{Root: root, data: diskState{Schema: 1, Settings: DefaultSettings(), Books: []Book{}}}
	path := filepath.Join(root, "state.json")
	b, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, err
	}
	if err == nil {
		if len(b) > 16<<20 {
			return nil, errors.New("library index exceeds 16 MB")
		}
		if err = json.Unmarshal(b, &s.data); err != nil {
			backup := path + ".corrupt-" + time.Now().Format("20060102-150405.000000000")
			if e := os.Rename(path, backup); e != nil {
				return nil, fmt.Errorf("preserve corrupt library: %w", e)
			}
			s.data = diskState{Schema: 1, Settings: DefaultSettings(), Books: []Book{}}
			s.Warning = "部分设置无法读取，原文件已备份，已恢复默认设置。"
		}
	}
	if s.data.Schema > 1 {
		return nil, errors.New("this library was written by a newer Leafhush version")
	}
	s.data.Settings.Validate()
	clean := s.data.Books[:0]
	for _, book := range s.data.Books {
		if validID(book.ID) {
			book.Position = max(0, min(book.Bytes, book.Position))
			clean = append(clean, book)
		}
	}
	s.data.Books = clean
	return s, nil
}

// validID 限制托管文件名为固定长度的十六进制 ID，阻止路径穿越。
func validID(id string) bool {
	if len(id) != 32 {
		return false
	}
	_, err := hex.DecodeString(id)
	return err == nil
}

// TextPath 返回托管正文路径；非法 ID 返回空字符串。
func (s *Store) TextPath(id string) string {
	if !validID(id) {
		return ""
	}
	return filepath.Join(s.Root, "books", id+".txt")
}

// CoverPath 返回托管 PNG 封面路径；非法 ID 返回空字符串。
func (s *Store) CoverPath(id string) string {
	if !validID(id) {
		return ""
	}
	return filepath.Join(s.Root, "covers", id+".png")
}

// Snapshot 返回书籍切片和配置的副本，单独复制 Hotkeys 避免调用方共享映射。
func (s *Store) Snapshot() ([]Book, Settings) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	b := append([]Book(nil), s.data.Books...)
	settings := s.data.Settings
	settings.Hotkeys = cloneHotkeys(settings.Hotkeys)
	return b, settings
}
func cloneHotkeys(source map[string]Hotkey) map[string]Hotkey {
	result := make(map[string]Hotkey, len(source))
	for k, v := range source {
		result[k] = v
	}
	return result
}

// SaveSettings 校验并保存配置；写入失败时回滚 Store 内的配置。
func (s *Store) SaveSettings(settings Settings) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	settings.Validate()
	settings.Hotkeys = cloneHotkeys(settings.Hotkeys)
	old := s.data.Settings
	s.data.Settings = settings
	if err := s.save(); err != nil {
		s.data.Settings = old
		return err
	}
	return nil
}

// save 序列化当前索引；调用方必须已经持有 mu 的写锁。
func (s *Store) save() error {
	s.data.Schema = 1
	b, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	return AtomicWrite(filepath.Join(s.Root, "state.json"), b)
}

// AtomicWrite 在目标文件同目录写入临时文件，刷新、关闭后再重命名替换目标。
// 中途失败会清理临时文件，避免直接截断目标文件后留下不完整内容。
func AtomicWrite(path string, b []byte) error {
	f, err := os.CreateTemp(filepath.Dir(path), ".leafhush-*")
	if err != nil {
		return err
	}
	name := f.Name()
	defer os.Remove(name)
	if err = f.Chmod(0600); err != nil {
		f.Close()
		return err
	}
	if _, err = f.Write(b); err != nil {
		f.Close()
		return err
	}
	if err = f.Sync(); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(name, path)
}

// Add 按正文哈希去重并保存托管副本；第二个返回值表示是否实际新增。
// 可选封面失败不阻止正文导入；索引保存失败时清理本次新增的托管文件。
func (s *Store) Add(imported ImportedBook) (Book, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	hash := fmt.Sprintf("%x", sha256.Sum256([]byte(imported.Text)))
	for _, b := range s.data.Books {
		if b.Hash == hash {
			return b, false, nil
		}
	}
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return Book{}, false, err
	}
	b := Book{ID: hex.EncodeToString(id[:]), Title: imported.Title, Author: imported.Author, Format: imported.Format, SourcePath: imported.SourcePath, Hash: hash, Bytes: len(imported.Text), Characters: utf8.RuneCountInString(imported.Text), ImportedAt: time.Now()}
	if err := AtomicWrite(s.TextPath(b.ID), []byte(imported.Text)); err != nil {
		return Book{}, false, err
	}
	if len(imported.Cover) > 0 {
		if err := s.writeCover(b.ID, bytes.NewReader(imported.Cover)); err == nil {
			b.Cover = true
		}
	}
	s.data.Books = append(s.data.Books, b)
	if err := s.save(); err != nil {
		s.data.Books = s.data.Books[:len(s.data.Books)-1]
		os.Remove(s.TextPath(b.ID))
		os.Remove(s.CoverPath(b.ID))
		return Book{}, false, err
	}
	return b, true, nil
}

// ReadText 读取托管正文，并再次限制读取量以应对磁盘文件被外部替换的情况。
func (s *Store) ReadText(id string) (string, error) {
	path := s.TextPath(id)
	if path == "" {
		return "", errors.New("invalid book ID")
	}
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, MaxBookBytes+1))
	if len(b) > MaxBookBytes {
		return "", errors.New("book exceeds size limit")
	}
	return string(b), err
}

// Update 在持锁期间修改并保存一本书，保存失败时恢复原记录。
// change 应只修改传入的记录，不得再次调用需要 Store 锁的方法。
func (s *Store) Update(id string, change func(*Book)) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.data.Books {
		if s.data.Books[i].ID == id {
			old := s.data.Books[i]
			change(&s.data.Books[i])
			if err := s.save(); err != nil {
				s.data.Books[i] = old
				return err
			}
			return nil
		}
	}
	return os.ErrNotExist
}

// Remove 先保存移除后的索引，再尝试清理托管正文和封面，不访问原始文件。
func (s *Store) Remove(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, b := range s.data.Books {
		if b.ID != id {
			continue
		}
		old := append([]Book(nil), s.data.Books...)
		s.data.Books = append(s.data.Books[:i], s.data.Books[i+1:]...)
		if err := s.save(); err != nil {
			s.data.Books = old
			return err
		}
		os.Remove(s.TextPath(id))
		os.Remove(s.CoverPath(id))
		return nil
	}
	return os.ErrNotExist
}

// SetCover 校验并转换自定义封面为 PNG，然后更新书籍的封面标记。
func (s *Store) SetCover(id, path string) error {
	if !validID(id) {
		return errors.New("invalid ID")
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	if err = s.writeCover(id, f); err != nil {
		return err
	}
	return s.Update(id, func(b *Book) { b.Cover = true })
}

// ClearCover 清除封面标记并删除托管封面；文件已不存在也视为成功。
func (s *Store) ClearCover(id string) error {
	if err := s.Update(id, func(b *Book) { b.Cover = false }); err != nil {
		return err
	}
	err := os.Remove(s.CoverPath(id))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
func (s *Store) writeCover(id string, r io.Reader) error {
	b, err := normalizeCover(r)
	if err != nil {
		return err
	}
	return AtomicWrite(s.CoverPath(id), b)
}

// LoadCover 在完整解码前校验文件大小和像素总量，返回用于预览的 PNG 数据。
func LoadCover(path string) ([]byte, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return normalizeCover(f)
}

// normalizeCover 将图片统一编码为 PNG，并限制输入大小及解码后的像素总量。
func normalizeCover(r io.Reader) ([]byte, error) {
	b, err := io.ReadAll(io.LimitReader(r, 20<<20+1))
	if err != nil {
		return nil, err
	}
	if len(b) > 20<<20 {
		return nil, errors.New("cover exceeds 20 MB")
	}
	config, _, err := image.DecodeConfig(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	if config.Width < 1 || config.Height < 1 || int64(config.Width)*int64(config.Height) > 16_000_000 {
		return nil, errors.New("cover exceeds 16 million pixels")
	}
	im, _, err := image.Decode(bytes.NewReader(b))
	if err != nil {
		return nil, err
	}
	var output bytes.Buffer
	if err = png.Encode(&output, im); err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}
