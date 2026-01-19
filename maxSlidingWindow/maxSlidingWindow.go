package maxSlidingWindow

func MaxSlidingWindow(nums []int, k int) []int {
	if k <= 0 || len(nums) == 0 || k > len(nums) {
		return nil
	}

	dq := make([]int, 0) // 存下标，保证对应值递减
	res := make([]int, 0, len(nums)-k+1)

	for r := 0; r < len(nums); r++ {
		// 1) 入队前：把队尾 <= nums[r] 的都弹掉
		for len(dq) > 0 && nums[dq[len(dq)-1]] <= nums[r] {
			dq = dq[:len(dq)-1]
		}
		dq = append(dq, r)

		// 2) 出队：把队头滑出窗口的弹掉
		L := r - k + 1
		if dq[0] < L {
			dq = dq[1:]
		}

		// 3) 取答案：窗口形成后，队头就是最大值
		if r >= k-1 {
			res = append(res, nums[dq[0]])
		}
	}
	return res
}
