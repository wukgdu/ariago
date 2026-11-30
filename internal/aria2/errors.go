package aria2

import "strconv"

// ErrorText turns aria2's errorCode into a Chinese explanation.
func ErrorText(code int) string {
	if text, ok := errorTexts[code]; ok {
		return text
	}
	if code <= 0 {
		return "无错误"
	}
	return "下载失败（错误码 " + strconv.Itoa(code) + "）"
}

var errorTexts = map[int]string{
	1:  "未知错误",
	2:  "连接超时",
	3:  "资源不存在",
	4:  "连续多次未找到文件",
	5:  "下载速度过慢，连接被中断",
	6:  "网络问题",
	7:  "下载未完成",
	8:  "服务器不支持断点续传",
	9:  "磁盘空间不足",
	10: "分片长度与控制文件不一致",
	11: "同一个文件正在下载",
	12: "同一个种子已经在任务中",
	13: "文件已存在",
	14: "文件重命名失败",
	15: "无法打开已有文件",
	16: "无法创建新文件",
	17: "文件系统错误",
	18: "无法创建目录",
	19: "域名解析失败",
	20: "无法解析 Metalink 文件",
	21: "FTP 命令失败",
	22: "HTTP 响应头异常",
	23: "重定向次数过多",
	24: "HTTP 认证失败",
	25: "无法解析 bencoded 文件",
	26: "种子文件损坏或缺少信息",
	27: "Magnet 链接格式错误",
	28: "无法识别的 aria2 选项",
	29: "远程服务器暂时无法处理请求",
	30: "JSON-RPC 解析错误",
	32: "文件校验失败",
}
