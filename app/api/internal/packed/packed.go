package packed

import "strconv"

// UnescapeUnicode 将形如"\uXXXX"的Unicode转义序列转换为对应的字符
func UnescapeUnicode(s string) (string, error) {
	var result []rune
	start := 0
	for i := 0; i < len(s); {
		if i+5 < len(s) && s[i:i+2] == "\\u" {
			// 提取Unicode转义序列
			hex := s[i+2 : i+6]
			r, err := strconv.ParseInt(hex, 16, 32)
			if err != nil {
				return "", err
			}
			// 将Unicode码点转换为rune
			result = append(result, rune(r))
			i += 6 // 跳过转义序列
		} else {
			// 如果不是Unicode转义序列，则直接追加字符
			result = append(result, []rune(s[start:i+1])...)
			start = i + 1
			i++
		}
	}
	// 将rune切片转换为字符串
	return string(result), nil
}
