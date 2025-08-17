package fileservice

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestRegisterFile(t *testing.T) {
	// 创建临时文件
	tempDir := t.TempDir()
	tempFile := filepath.Join(tempDir, "test.txt")
	err := os.WriteFile(tempFile, []byte("测试内容"), 0644)
	assert.NoError(t, err)

	// 注册文件
	fileID := "test-file-id"
	fileName := "test.txt"
	expiry := time.Now().Add(15 * time.Minute)
	err = RegisterFile(fileID, tempFile, fileName, expiry)

	// 断言
	assert.NoError(t, err)

	// 检查文件是否存在于存储中
	filesMutex.RLock()
	file, exists := files[fileID]
	filesMutex.RUnlock()

	assert.True(t, exists)
	assert.Equal(t, fileID, file.ID)
	assert.Equal(t, tempFile, file.Path)
	assert.Equal(t, fileName, file.Name)
	assert.Equal(t, int64(len("测试内容")), file.Size)
	assert.False(t, file.Downloaded)
	assert.Equal(t, expiry.Unix(), file.Expiry.Unix())

	// 清理
	CleanupFile(fileID)
}

func TestRegisterFileWithEmptyID(t *testing.T) {
	err := RegisterFile("", "path", "name", time.Now())
	assert.Error(t, err)
}

func TestRegisterFileWithNonExistentPath(t *testing.T) {
	err := RegisterFile("id", "/non/existent/path", "name", time.Now())
	assert.Error(t, err)
}

func TestGetFile(t *testing.T) {
	// 创建临时文件
	tempDir := t.TempDir()
	tempFile := filepath.Join(tempDir, "test.txt")
	err := os.WriteFile(tempFile, []byte("测试内容"), 0644)
	assert.NoError(t, err)

	// 注册文件
	fileID := "test-file-id"
	fileName := "test.txt"
	expiry := time.Now().Add(15 * time.Minute)
	err = RegisterFile(fileID, tempFile, fileName, expiry)
	assert.NoError(t, err)

	// 获取文件
	path, name, err := GetFile(fileID)

	// 断言
	assert.NoError(t, err)
	assert.Equal(t, tempFile, path)
	assert.Equal(t, fileName, name)

	// 检查下载状态
	filesMutex.RLock()
	file := files[fileID]
	filesMutex.RUnlock()
	assert.True(t, file.Downloaded)

	// 清理
	CleanupFile(fileID)
}

func TestGetNonExistentFile(t *testing.T) {
	_, _, err := GetFile("non-existent-file-id")
	assert.Error(t, err)
}

func TestGetExpiredFile(t *testing.T) {
	// 创建临时文件
	tempDir := t.TempDir()
	tempFile := filepath.Join(tempDir, "test.txt")
	err := os.WriteFile(tempFile, []byte("测试内容"), 0644)
	assert.NoError(t, err)

	// 注册已过期文件
	fileID := "expired-file-id"
	fileName := "test.txt"
	expiry := time.Now().Add(-1 * time.Minute) // 过期时间在过去
	err = RegisterFile(fileID, tempFile, fileName, expiry)
	assert.NoError(t, err)

	// 获取文件
	_, _, err = GetFile(fileID)

	// 断言
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "已过期")

	// 清理
	CleanupFile(fileID)
}

func TestCleanupFile(t *testing.T) {
	// 创建临时文件
	tempDir := t.TempDir()
	tempFile := filepath.Join(tempDir, "test.txt")
	err := os.WriteFile(tempFile, []byte("测试内容"), 0644)
	assert.NoError(t, err)

	// 注册文件
	fileID := "cleanup-test-file-id"
	fileName := "test.txt"
	expiry := time.Now().Add(15 * time.Minute)
	err = RegisterFile(fileID, tempFile, fileName, expiry)
	assert.NoError(t, err)

	// 清理文件
	CleanupFile(fileID)

	// 检查文件是否从存储中删除
	filesMutex.RLock()
	_, exists := files[fileID]
	filesMutex.RUnlock()
	assert.False(t, exists)

	// 检查文件是否从磁盘删除
	_, err = os.Stat(tempFile)
	assert.True(t, os.IsNotExist(err))
}

func TestListFiles(t *testing.T) {
	// 清理现有文件
	filesMutex.Lock()
	oldFiles := files
	files = make(map[string]FileInfo)
	filesMutex.Unlock()

	// 创建临时文件
	tempDir := t.TempDir()
	
	// 注册多个文件
	for i := 1; i <= 3; i++ {
		tempFile := filepath.Join(tempDir, "test"+string('0'+i)+".txt")
		err := os.WriteFile(tempFile, []byte("测试内容"), 0644)
		assert.NoError(t, err)
		
		fileID := "list-test-file-id-" + string('0'+i)
		fileName := "test" + string('0'+i) + ".txt"
		expiry := time.Now().Add(15 * time.Minute)
		err = RegisterFile(fileID, tempFile, fileName, expiry)
		assert.NoError(t, err)
	}

	// 列出文件
	fileList := ListFiles()

	// 断言
	assert.Equal(t, 3, len(fileList))

	// 清理
	for i := 1; i <= 3; i++ {
		fileID := "list-test-file-id-" + string('0'+i)
		CleanupFile(fileID)
	}

	// 恢复原始文件
	filesMutex.Lock()
	files = oldFiles
	filesMutex.Unlock()
}

func TestCleanupExpiredFiles(t *testing.T) {
	// 清理现有文件
	filesMutex.Lock()
	oldFiles := files
	files = make(map[string]FileInfo)
	filesMutex.Unlock()

	// 创建临时文件
	tempDir := t.TempDir()
	
	// 注册过期文件
	tempFile1 := filepath.Join(tempDir, "expired.txt")
	err := os.WriteFile(tempFile1, []byte("过期内容"), 0644)
	assert.NoError(t, err)
	fileID1 := "expired-file-id"
	err = RegisterFile(fileID1, tempFile1, "expired.txt", time.Now().Add(-1*time.Minute))
	assert.NoError(t, err)
	
	// 注册未过期文件
	tempFile2 := filepath.Join(tempDir, "valid.txt")
	err = os.WriteFile(tempFile2, []byte("有效内容"), 0644)
	assert.NoError(t, err)
	fileID2 := "valid-file-id"
	err = RegisterFile(fileID2, tempFile2, "valid.txt", time.Now().Add(15*time.Minute))
	assert.NoError(t, err)

	// 清理过期文件
	count := CleanupExpiredFiles()

	// 断言
	assert.Equal(t, 1, count) // 应该清理了1个文件
	
	// 检查过期文件是否被删除
	filesMutex.RLock()
	_, exists1 := files[fileID1]
	_, exists2 := files[fileID2]
	filesMutex.RUnlock()
	
	assert.False(t, exists1)
	assert.True(t, exists2)

	// 检查文件是否从磁盘删除
	_, err = os.Stat(tempFile1)
	assert.True(t, os.IsNotExist(err))
	
	_, err = os.Stat(tempFile2)
	assert.NoError(t, err)

	// 清理
	CleanupFile(fileID2)

	// 恢复原始文件
	filesMutex.Lock()
	files = oldFiles
	filesMutex.Unlock()
}
