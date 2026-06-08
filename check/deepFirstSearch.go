package check

type SearchStats struct {
	NodesVisited int
	Backtracks   int
	Guesses      int
	MaxDepth     int
}

func CloneBoard(src *[9][9]string) [9][9]string {
	var dst [9][9]string
	dst = *src
	return dst
}

func Contradiction(
	task *[9][9]string,
	draftSheet *[9][9]string,
) bool {

	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {

			if task[r][c] == "0" &&
				len(draftSheet[r][c]) == 0 {

				return true
			}
		}
	}

	return false
}

func FindBestCell(
	task *[9][9]string,
	draftSheet *[9][9]string,
) (int, int, string, bool) {

	bestLen := 10
	bestR := -1
	bestC := -1
	bestCandidates := ""

	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {

			if task[r][c] != "0" {
				continue
			}

			l := len(draftSheet[r][c])

			if l > 1 && l < bestLen {
				bestLen = l
				bestR = r
				bestC = c
				bestCandidates = draftSheet[r][c]
			}
		}
	}

	if bestR == -1 {
		return 0, 0, "", false
	}

	return bestR, bestC, bestCandidates, true
}

func SolveLogic(
	task *[9][9]string,
	draftSheet *[9][9]string,
) {

	stS := true
	stHS := true
	stV := true

	for (stS || stHS) && stV {

		stS = Singles(draftSheet, task)

		stV = Voids(task)

		stHS = HiddenSingles(draftSheet, task)

		stV = Voids(task)
	}
}

func DeepSearch(
	task *[9][9]string,
	draftSheet *[9][9]string,
	stats *SearchStats,
	depth int,
) bool {

	stats.NodesVisited++

	if depth > stats.MaxDepth {
		stats.MaxDepth = depth
	}

	SolveLogic(task, draftSheet)

	if !Voids(task) {
		return true
	}

	if Contradiction(task, draftSheet) {
		return false
	}

	r, c, candidates, ok := FindBestCell(
		task,
		draftSheet,
	)

	if !ok {
		return false
	}

	for _, candidate := range candidates {

		stats.Guesses++

		value := string(candidate)

		taskCopy := CloneBoard(task)
		draftCopy := CloneBoard(draftSheet)

		taskCopy[r][c] = value
		draftCopy[r][c] = value

		Assign(
			&draftCopy,
			value,
			r,
			c,
		)

		if DeepSearch(
			&taskCopy,
			&draftCopy,
			stats,
			depth+1,
		) {

			*task = taskCopy
			*draftSheet = draftCopy

			return true
		}

		stats.Backtracks++
	}

	return false
}
