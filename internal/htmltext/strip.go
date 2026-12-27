// Package htmltext 提供富文本 HTML 到纯文本的转换工具。
// 用于邮件正文、Telegram 消息等不能渲染 HTML 的场景，保留段落/换行结构并去除标签。
//
// 注意：telegram-bot 子模块（独立 go.mod）中存在同源实现，修改时请同步。
package htmltext

import "strings"

// StripToPlainText 将 HTML 富文本转为纯文本：保留段落/换行/列表结构，折叠连续空行。
// 对常见块级标签替换为换行，剥离所有标签，解码常见实体。
func StripToPlainText(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	replacer := strings.NewReplacer(
		"<br>", "\n", "<br/>", "\n", "<br />", "\n",
		"</p>", "\n\n", "</div>", "\n", "</li>", "\n",
		"<li>", "• ",
	)
	s = replacer.Replace(s)

	var out strings.Builder
	out.Grow(len(s))
	inTag := false
	for _, r := range s {
		switch {
		case r == '<':
			inTag = true
		case r == '>':
			inTag = false
		case !inTag:
			out.WriteRune(r)
		}
	}
	text := out.String()

	entityReplacer := strings.NewReplacer(
		"&nbsp;", " ", "&amp;", "&", "&lt;", "<", "&gt;", ">",
		"&quot;", "\"", "&#39;", "'",
	)
	text = entityReplacer.Replace(text)

	lines := strings.Split(text, "\n")
	cleaned := make([]string, 0, len(lines))
	prevBlank := false
	for _, line := range lines {
		trimmed := strings.TrimRight(line, " \t")
		if trimmed == "" {
			if prevBlank {
				continue
			}
			prevBlank = true
		} else {
			prevBlank = false
		}
		cleaned = append(cleaned, trimmed)
	}
	return strings.TrimSpace(strings.Join(cleaned, "\n"))
}

// StripMapToPlainText 将多语言文本对象中的字符串值转为纯文本。
// 非字符串值原样保留，返回新 map，避免改写调用方持有的上游响应对象。
func StripMapToPlainText(raw map[string]interface{}) map[string]interface{} {
	if raw == nil {
		return nil
	}
	cleaned := make(map[string]interface{}, len(raw))
	for key, value := range raw {
		if text, ok := value.(string); ok {
			cleaned[key] = StripToPlainText(text)
			continue
		}
		cleaned[key] = value
	}
	return cleaned
}

// StripEmoji removes common Unicode emoji and their presentation/joiner runes.
// A space is left where an emoji was removed so adjacent title words do not get
// concatenated; repeated whitespace is then collapsed for compact product titles.
func StripEmoji(raw string) string {
	if raw == "" {
		return ""
	}

	var out strings.Builder
	out.Grow(len(raw))
	for _, r := range raw {
		if isEmojiRune(r) {
			out.WriteRune(' ')
			continue
		}
		if r == '\ufe0e' || r == '\ufe0f' || r == '\u200d' || r == '\u20e3' {
			continue
		}
		out.WriteRune(r)
	}
	return strings.Join(strings.Fields(out.String()), " ")
}

func isEmojiRune(r rune) bool {
	return (r >= 0x1f000 && r <= 0x1faff) ||
		(r >= 0x2600 && r <= 0x27bf)
}

// StripMapToPlainTextWithoutEmoji converts localized HTML text to compact
// plain titles and removes emoji from each string value.
func StripMapToPlainTextWithoutEmoji(raw map[string]interface{}) map[string]interface{} {
	if raw == nil {
		return nil
	}
	cleaned := make(map[string]interface{}, len(raw))
	for key, value := range raw {
		if text, ok := value.(string); ok {
			cleaned[key] = StripEmoji(StripToPlainText(text))
			continue
		}
		cleaned[key] = value
	}
	return cleaned
}
