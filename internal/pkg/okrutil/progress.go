package okrutil

// ComputeKRProgress 计算单条 KR 进度：(当前-初始)/(目标-初始)，限定 [0,100]。
// 当目标值等于初始值（无变化空间）时返回 0。
func ComputeKRProgress(initial, current, target float64) float64 {
	if target == initial {
		return 0
	}
	p := (current - initial) / (target - initial) * 100
	if p < 0 {
		return 0
	}
	if p > 100 {
		return 100
	}
	return p
}

// ProgressColor 进度颜色标识：绿色(≥70%)/黄色(30%-70%)/红色(<30%)。
func ProgressColor(progress float64) string {
	switch {
	case progress >= 70:
		return "green"
	case progress >= 30:
		return "yellow"
	default:
		return "red"
	}
}

// ComputeObjectiveProgress 按 KR 权重加权计算目标进度。
// weight 为各 KR 的权重，progress 为对应进度。无 KR 时返回 0。
func ComputeObjectiveProgress(weights []int, progresses []float64) float64 {
	if len(weights) != len(progresses) || len(weights) == 0 {
		return 0
	}
	totalW := 0
	for _, w := range weights {
		totalW += w
	}
	if totalW == 0 {
		return 0
	}
	var sum float64
	for i := range weights {
		sum += float64(weights[i]) * progresses[i]
	}
	return sum / float64(totalW)
}
