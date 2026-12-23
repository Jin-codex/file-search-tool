package main

import (
	"bufio"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// 检索单个文件，返回匹配的行号
func searchFile(path, keyword string) ([]int, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var lines []int
	scanner := bufio.NewScanner(f)
	// 自定义 Buffer：初始 64KB，最大 1MB，处理超长行
	scanner.Buffer(make([]byte, 64*1024), 1024*1024)

	lineNum := 0
	for scanner.Scan() {
		lineNum++
		if strings.Contains(scanner.Text(), keyword) {
			lines = append(lines, lineNum)
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return lines, nil
}

func main() {
	root := flag.String("path", ".", "要搜索的目录")
	keyword := flag.String("keyword", "", "要搜索的关键词")
	flag.Parse()

	if *keyword == "" {
		fmt.Println("请提供 -keyword 参数")
		os.Exit(1)
	}

	err := filepath.WalkDir(*root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			fmt.Fprintf(os.Stderr, "访问异常 %s: %v\n", path, err)
			return nil // 统一处理权限/不存在等异常，继续遍历
		}
		if d.IsDir() {
			return nil
		}
		lines, err := searchFile(path, *keyword)
		if err != nil {
			fmt.Fprintf(os.Stderr, "读取失败 %s: %v\n", path, err)
			return nil
		}
		for _, ln := range lines {
			fmt.Printf("%s:%d\n", path, ln)
		}
		return nil
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "遍历失败: %v\n", err)
		os.Exit(1)
	}
}
