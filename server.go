package main

import (
	"bytes"
	_ "embed"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

//go:embed index.html
var page string

const addr = "127.0.0.1:18736"
const origin = "http://" + addr

var nonce string
var client = &http.Client{Timeout: 110 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}

type input struct{ Key, Endpoint, Model, Text string }

func handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Frame-Options", "DENY")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if r.Host != addr {
		w.WriteHeader(403)
		return
	}
	if r.Method == "GET" && r.URL.Path == "/" {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		io.WriteString(w, strings.Replace(page, "LOCAL_NONCE", nonce, 1))
		return
	}
	if r.Method != "POST" || (r.URL.Path != "/ask" && r.URL.Path != "/models") || r.Header.Get("Origin") != origin || r.Header.Get("X-Mojian") != nonce || nonce == "" {
		w.WriteHeader(403)
		return
	}
	listing := r.URL.Path == "/models"
	var q input
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 100000)).Decode(&q) != nil || q.Key == "" || (!listing && (q.Model == "" || q.Text == "")) {
		http.Error(w, "请检查设置或缩短内容。", 400)
		return
	}
	suffix := "/chat/completions"
	if listing {
		suffix = "/models"
	}
	u, err := url.Parse(q.Endpoint)
	if err != nil || (u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "127.0.0.1" || u.Hostname() == "localhost" || u.Hostname() == "::1"))) || u.User != nil || u.Hostname() == "" || u.RawQuery != "" || u.Fragment != "" || !strings.HasSuffix(u.Path, suffix) {
		http.Error(w, "请核对地址。仅本机回环地址允许 HTTP。", 400)
		return
	}
	data, _ := json.Marshal(map[string]any{"model": q.Model, "stream": false, "messages": []map[string]string{{"role": "user", "content": q.Text}}})
	method := "POST"
	if listing {
		method = "GET"
		data = nil
	}
	req, err := http.NewRequestWithContext(r.Context(), method, u.String(), bytes.NewReader(data))
	if err != nil {
		http.Error(w, "地址格式有误。", 400)
		return
	}
	req.Header.Set("Authorization", "Bearer "+q.Key)
	req.Header.Set("Content-Type", "application/json")
	cl := *client
	if listing {
		cl.Timeout = 15 * time.Second
	}
	res, err := cl.Do(req)
	if err != nil {
		if u.Scheme == "http" {
			http.Error(w, "无法连接本机 "+u.Host+"，请检查网关是否已启动、端口是否正确，或请求是否超时。", 502)
		} else {
			http.Error(w, "无法连接服务或等待超时，请检查地址与网络。", 502)
		}
		return
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		s := map[int]string{400: "请检查模型名称及请求格式。", 401: "密钥无效或所属地域不符。", 402: "余额不足。", 403: "请核对模型权限。", 404: "请核对接口路径和模型名称。", 429: "请求过于频繁或额度不足。"}[res.StatusCode]
		if listing && (res.StatusCode == 404 || res.StatusCode == 405) {
			s = "请检查根地址是否包含 /v1。若网关不提供模型列表，可手填模型 ID 并测试对话。"
		}
		if s == "" {
			s = "请检查服务商状态和接口地址。"
		}
		http.Error(w, fmt.Sprintf("服务商返回 %d，%s", res.StatusCode, s), 502)
		return
	}
	if listing {
		var value any
		if json.NewDecoder(io.LimitReader(res.Body, 8<<20)).Decode(&value) != nil {
			http.Error(w, "返回内容不是模型列表，请核对接口根地址。", 502)
			return
		}
		if obj, ok := value.(map[string]any); ok {
			value = obj["data"]
			if value == nil {
				value = obj["models"]
			}
		}
		items, _ := value.([]any)
		ids := []string{}
		seen := map[string]bool{}
		for _, entry := range items {
			id, _ := entry.(string)
			if row, ok := entry.(map[string]any); ok {
				id, _ = row["id"].(string)
				if id == "" {
					id, _ = row["name"].(string)
				}
			}
			id = strings.TrimSpace(id)
			if id != "" && !seen[id] && id != q.Key {
				seen[id] = true
				ids = append(ids, id)
			}
		}
		if len(ids) == 0 {
			http.Error(w, "未取得模型 ID，请检查密钥权限或手填模型后测试对话。", 502)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(ids)
		return
	}
	var result struct {
		Choices []struct{ Message struct{ Content string } }
	}
	if json.NewDecoder(io.LimitReader(res.Body, 4<<20)).Decode(&result) != nil || len(result.Choices) == 0 || strings.TrimSpace(result.Choices[0].Message.Content) == "" {
		http.Error(w, "未收到正文，请确认模型支持 Chat Completions。", 502)
		return
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	io.WriteString(w, strings.ReplaceAll(result.Choices[0].Message.Content, q.Key, "***"))
}
