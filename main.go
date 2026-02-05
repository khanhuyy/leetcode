package main

import "fmt"

// Given a string s, return the longest palindromic (A substring is a contiguous non-empty sequence of characters within a string.) substring in s.
//Example 1:
//
//Input: s = "babad"
//Output: "bab"
//Explanation: "aba" is also a valid answer.
//Example 2:
//
//Input: s = "cbbd"
//Output: "bb"

func longestPalindrome(s string) string {
	if len(s) < 1 {
		return ""
	}

	start, end := 0, 0

	for i := 0; i < len(s); i++ {
		// Trường hợp chuỗi đối xứng lẻ (ví dụ: "aba")
		len1 := expandAroundCenter(s, i, i)
		// Trường hợp chuỗi đối xứng chẵn (ví dụ: "abba")
		len2 := expandAroundCenter(s, i, i+1)

		// Lấy độ dài lớn nhất giữa hai trường hợp
		maxLen := len1
		if len2 > len1 {
			maxLen = len2
		}

		// Nếu tìm được chuỗi dài hơn hiện tại, cập nhật vị trí start và end
		if maxLen > (end - start) {
			start = i - (maxLen-1)/2
			end = i + maxLen/2
		}
	}

	return s[start : end+1]
}

func expandAroundCenter(s string, left int, right int) int {
	L, R := left, right
	// Mở rộng ra hai bên khi ký tự bên trái vẫn bằng ký tự bên phải
	for L >= 0 && R < len(s) && s[L] == s[R] {
		L--
		R++
	}
	// Độ dài của chuỗi đối xứng tìm được
	return R - L - 1
}

func main() {
	s := "babad"
	fmt.Println(longestPalindrome(s))
}
