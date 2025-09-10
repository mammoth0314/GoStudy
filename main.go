package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"time"
)

// Memo 结构体定义
type Memo struct {
	ID        int       `json:"id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
}

var memos []Memo
var filePath = "memos.json"

func init() {
	loadMemosFromFile()
}

// 从文件加载备忘录
func loadMemosFromFile() {

	// 检查文件是否存在
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		// 文件不存在，初始化空切片
		memos = []Memo{}
		return
	}

	// 读取文件内容
	data, err := os.ReadFile(filePath)
	if err != nil {
		fmt.Printf("Error reading file: %v\n", err)
		memos = []Memo{}
		return
	}

	// 解析JSON
	if err := json.Unmarshal(data, &memos); err != nil {
		fmt.Printf("Error parsing JSON: %v\n", err)
		memos = []Memo{}
		return
	}
}
func saveMemosToFile() error {
	data, err := json.MarshalIndent(memos, "", "  ")
	if err != nil {
		return err
	}

	// 写入文件
	return os.WriteFile(filePath, data, 0644)
}
func insertMemo(w http.ResponseWriter, r *http.Request) {
	if r.Method != "POST" {
		http.Error(w, "请求方法不对", http.StatusMethodNotAllowed)
		return
	}
	// 解析请求体
	var request struct {
		Content string `json:"content"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "无效的JSON", http.StatusBadRequest)
		return
	}

	if request.Content == "" {
		http.Error(w, "没有内容", http.StatusBadRequest)
		return
	}

	newMemos := Memo{
		ID:        len(memos) + 1,
		Content:   request.Content,
		CreatedAt: time.Now(),
	}

	memos = append(memos, newMemos)
	if err := saveMemosToFile(); err != nil {
		http.Error(w, "保存失败", http.StatusInternalServerError)
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"code":    200,
		"message": "添加成功",
		"data":    newMemos.ID,
	})
}

func getMemos(w http.ResponseWriter, r *http.Request) {
	if r.Method != "GET" {
		http.Error(w, "请求方法不对", http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(memos)
}

func main() {
	http.HandleFunc("/memo", insertMemo)
	http.HandleFunc("/memos", getMemos)

	if err := http.ListenAndServe(":8080", nil); err != nil {
		fmt.Printf("Error: %s\n", err)

	}
}
