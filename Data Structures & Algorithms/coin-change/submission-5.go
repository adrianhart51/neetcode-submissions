func coinChange(coins []int, amount int) int {
	// dfs deduct amount with used coin until 0
	// total deduction until below 0 then not valid
	memo := make(map[int]int)
	
	var dfs func(int) int

	dfs = func(remaining int) int {
		if remaining == 0 {
			return 0
		}

		if val, ok := memo[remaining]; ok {
			return val
		}

		result := math.MaxInt32
		for _, coin := range coins {
			newRemaining := remaining - coin
			if newRemaining >= 0 {
				result = min(result, 1+dfs(newRemaining))
			}
		}

		memo[remaining] = result

		return memo[remaining]
	}

	minCoins := dfs(amount)
	if minCoins >= math.MaxInt32 {
		return -1
	}
	
	return minCoins
}
