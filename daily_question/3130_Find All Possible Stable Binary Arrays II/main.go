package main

import "fmt"

// https://leetcode.com/problems/find-all-possible-stable-binary-arrays-ii/description/?envType=daily-question&envId=2026-03-10

func numberOfStableArrays(zero int, one int, limit int) int {
	const MOD = 1_000_000_007
	// dp[i][j][k] -> i zeros, j ones, ending in digit k (0 or 1)
	dp := make([][][2]int, zero+1)
	for i := range dp {
		dp[i] = make([][2]int, one+1)
	}

	// Base Cases: Arrays with only 0s or only 1s up to the limit
	for i := 0; i <= min(zero, limit); i++ {
		dp[i][0][0] = 1
	}
	for j := 0; j <= min(one, limit); j++ {
		dp[0][j][1] = 1
	}

	for i := 1; i <= zero; i++ {
		for j := 1; j <= one; j++ {
			// Case ending in 0:
			// We can append a 0 to any stable array of (i-1, j)
			// But we must subtract cases that would result in > limit 0s.
			// Specifically, we subtract cases where we had (i-limit-1, j) ending in 1,
			// because adding limit+1 zeros to that would be illegal.
			val0 := (dp[i-1][j][0] + dp[i-1][j][1]) % MOD
			if i > limit {
				val0 = (val0 - dp[i-limit-1][j][1] + MOD) % MOD
			}
			dp[i][j][0] = val0

			// Case ending in 1:
			val1 := (dp[i][j-1][0] + dp[i][j-1][1]) % MOD
			if j > limit {
				val1 = (val1 - dp[i][j-limit-1][0] + MOD) % MOD
			}
			dp[i][j][1] = val1
		}
	}

	return (dp[zero][one][0] + dp[zero][one][1]) % MOD
}

func main() {
	fmt.Println(numberOfStableArrays(1, 1, 2))
}
