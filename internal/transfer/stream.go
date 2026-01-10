package transfer

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

// TransferType represents the type of data being transferred
type TransferType string

const (
	TransferTypeFile   TransferType = "file"
	TransferTypeFolder TransferType = "folder"
	TransferTypeEOF    TransferType = "eof"
)

// Header contains metadata about the data being transferred
type Header struct {
	Type         TransferType `json:"type"`
	ResourceID   int          `json:"resource_id"`
	RelativePath string       `json:"relative_path"` // relative to root for folders
	Size         int64        `json:"size"`
	IsDir        bool         `json:"is_dir"`
}

// FileSystem abstracts file operations for testability
type FileSystem interface {
	Open(path string) (io.ReadCloser, error)
	Create(path string) (io.WriteCloser, error)
	MkdirAll(path string, perm os.FileMode) error
	Walk(root string, fn filepath.WalkFunc) error
	Stat(path string) (os.FileInfo, error)
}

// OSFileSystem implements FileSystem using os package
type OSFileSystem struct{}

func (OSFileSystem) Open(path string) (io.ReadCloser, error) {
	return os.Open(path)
}

func (OSFileSystem) Create(path string) (io.WriteCloser, error) {
	return os.Create(path)
}

func (OSFileSystem) MkdirAll(path string, perm os.FileMode) error {
	return os.MkdirAll(path, perm)
}

func (OSFileSystem) Walk(root string, fn filepath.WalkFunc) error {
	return filepath.Walk(root, fn)
}

func (OSFileSystem) Stat(path string) (os.FileInfo, error) {
	return os.Stat(path)
}

// Sender handles sending files and folders
type Sender struct {
	fs     FileSystem
	writer *bufio.Writer
}

func NewSender(fs FileSystem, writer *bufio.Writer) *Sender {
	return &Sender{
		fs:     fs,
		writer: writer,
	}
}

// SendFile sends a single file with its metadata
func (s *Sender) SendFile(resourceID int, filePath string) error {
	fmt.Printf("[transfer] sending file: id=%d, path=%s\n", resourceID, filePath)

	stat, err := s.fs.Stat(filePath)
	if err != nil {
		return fmt.Errorf("stat file: %w", err)
	}

	header := Header{
		Type:         TransferTypeFile,
		ResourceID:   resourceID,
		RelativePath: filepath.Base(filePath),
		Size:         stat.Size(),
		IsDir:        false,
	}

	if err := s.sendHeader(header); err != nil {
		return fmt.Errorf("send header: %w", err)
	}

	if err := s.sendFileContent(filePath, stat.Size()); err != nil {
		return fmt.Errorf("send file content: %w", err)
	}

	fmt.Printf("[transfer] file sent successfully: %s\n", filePath)
	return nil
}

// SendFolder sends a folder with all its contents, preserving hierarchy
func (s *Sender) SendFolder(resourceID int, folderPath string) error {
	fmt.Printf("[transfer] sending folder: id=%d, path=%s\n", resourceID, folderPath)

	// Clean and normalize the path
	folderPath = filepath.Clean(folderPath)
	basePath := filepath.Dir(folderPath)

	err := s.fs.Walk(folderPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		// Calculate relative path from the parent directory
		relPath, err := filepath.Rel(basePath, path)
		if err != nil {
			return fmt.Errorf("calculate relative path: %w", err)
		}

		header := Header{
			Type:         TransferTypeFolder,
			ResourceID:   resourceID,
			RelativePath: filepath.ToSlash(relPath), // Use forward slashes for cross-platform
			IsDir:        info.IsDir(),
		}

		if !info.IsDir() {
			header.Size = info.Size()
		}

		if err := s.sendHeader(header); err != nil {
			return fmt.Errorf("send header for %s: %w", path, err)
		}

		// Send file content if it's a file
		if !info.IsDir() {
			if err := s.sendFileContent(path, info.Size()); err != nil {
				return fmt.Errorf("send content for %s: %w", path, err)
			}
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("walk folder: %w", err)
	}

	fmt.Printf("[transfer] folder sent successfully: %s\n", folderPath)
	return nil
}

// SendEOF sends end-of-transfer marker
func (s *Sender) SendEOF() error {
	header := Header{
		Type: TransferTypeEOF,
	}
	return s.sendHeader(header)
}

func (s *Sender) sendHeader(header Header) error {
	data, err := json.Marshal(header)
	if err != nil {
		return fmt.Errorf("marshal header: %w", err)
	}

	// Write header length (4 bytes) + newline + header JSON + newline
	if _, err := fmt.Fprintf(s.writer, "%d\n", len(data)); err != nil {
		return fmt.Errorf("write header length: %w", err)
	}

	if _, err := s.writer.Write(data); err != nil {
		return fmt.Errorf("write header data: %w", err)
	}

	if err := s.writer.WriteByte('\n'); err != nil {
		return fmt.Errorf("write header delimiter: %w", err)
	}

	if err := s.writer.Flush(); err != nil {
		return fmt.Errorf("flush header: %w", err)
	}

	return nil
}

func (s *Sender) sendFileContent(path string, size int64) error {
	file, err := s.fs.Open(path)
	if err != nil {
		return fmt.Errorf("open file: %w", err)
	}
	defer file.Close()

	written, err := io.CopyN(s.writer, file, size)
	if err != nil {
		return fmt.Errorf("copy file content: %w", err)
	}

	if written != size {
		return fmt.Errorf("size mismatch: wrote %d, expected %d", written, size)
	}

	if err := s.writer.Flush(); err != nil {
		return fmt.Errorf("flush file content: %w", err)
	}

	return nil
}

// Receiver handles receiving files and folders
type Receiver struct {
	fs      FileSystem
	reader  *bufio.Reader
	saveDir string
}

func NewReceiver(fs FileSystem, reader *bufio.Reader, saveDir string) *Receiver {
	return &Receiver{
		fs:      fs,
		reader:  reader,
		saveDir: saveDir,
	}
}

// Receive receives all transferred data until EOF
func (r *Receiver) Receive() error {
	fmt.Printf("[transfer] starting receive to: %s\n", r.saveDir)

	for {
		header, err := r.receiveHeader()
		if err != nil {
			return fmt.Errorf("receive header: %w", err)
		}

		if header.Type == TransferTypeEOF {
			fmt.Println("[transfer] received EOF marker")
			break
		}

		if err := r.handleTransfer(header); err != nil {
			return fmt.Errorf("handle transfer: %w", err)
		}
	}

	fmt.Println("[transfer] receive completed successfully")
	return nil
}

func (r *Receiver) receiveHeader() (*Header, error) {
	// Read header length
	var headerLen int
	if _, err := fmt.Fscanf(r.reader, "%d\n", &headerLen); err != nil {
		return nil, fmt.Errorf("read header length: %w", err)
	}

	// Read header JSON
	headerData := make([]byte, headerLen)
	if _, err := io.ReadFull(r.reader, headerData); err != nil {
		return nil, fmt.Errorf("read header data: %w", err)
	}

	// Read delimiter
	if _, err := r.reader.ReadByte(); err != nil {
		return nil, fmt.Errorf("read header delimiter: %w", err)
	}

	var header Header
	if err := json.Unmarshal(headerData, &header); err != nil {
		return nil, fmt.Errorf("unmarshal header: %w", err)
	}

	return &header, nil
}

func (r *Receiver) handleTransfer(header *Header) error {
	// Convert forward slashes back to platform-specific separators
	targetPath := filepath.Join(r.saveDir, filepath.FromSlash(header.RelativePath))

	if header.IsDir {
		fmt.Printf("[transfer] creating directory: %s\n", targetPath)
		if err := r.fs.MkdirAll(targetPath, 0755); err != nil {
			return fmt.Errorf("create directory %s: %w", targetPath, err)
		}
		return nil
	}

	fmt.Printf("[transfer] receiving file: %s (size: %d bytes)\n", targetPath, header.Size)

	// Ensure parent directory exists
	parentDir := filepath.Dir(targetPath)
	if err := r.fs.MkdirAll(parentDir, 0755); err != nil {
		return fmt.Errorf("create parent directory %s: %w", parentDir, err)
	}

	// Create and write file
	file, err := r.fs.Create(targetPath)
	if err != nil {
		return fmt.Errorf("create file %s: %w", targetPath, err)
	}
	defer file.Close()

	written, err := io.CopyN(file, r.reader, header.Size)
	if err != nil {
		return fmt.Errorf("copy file content: %w", err)
	}

	if written != header.Size {
		return fmt.Errorf("size mismatch for %s: received %d, expected %d", targetPath, written, header.Size)
	}

	fmt.Printf("[transfer] file received: %s\n", targetPath)
	return nil
}
