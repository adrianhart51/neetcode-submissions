func coinChange(coins []int, amount int) int {
	// dfs deduct amount with used coin until 0
	// total deduction until below 0 then not valid
	memo := make(map[int]int)
	
	var dfs func(int) int

	dfs = func(amt int) int {
		if amt <= 0 {
			return 0
		}

		if val, ok := memo[amt]; ok {
			return val
		}

		result := math.MaxInt32
		for _, coin := range coins {
			remaining := amt - coin
			if remaining >= 0 {
				result = min(result, 1+dfs(remaining))
			}
		}

		memo[amt] = result

		return memo[amt]
	}

	minCoins := dfs(amount)
	if minCoins >= math.MaxInt32 {
		return -1
	}
	
	return minCoins
}
