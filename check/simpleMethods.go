package check

import (
	"strconv"
	"strings"
)

// Функция фиксации значения, она же вызывает исключение
func Assign(draftSheet *[9][9]string, value string, r int, c int) {
	draftSheet[r][c] = value
	eliminate(draftSheet, value, r, c)
}

// Функция исключения кандидата у соседей
func eliminate(draftSheet *[9][9]string, value string, r int, c int) {
	// Исключаем кандидата в рамках строки
	for i := 0; i < 9; i++ {
		if i != c {
			(*draftSheet)[r][i] = strings.Replace(draftSheet[r][i], value, "", -1)
		}
	}

	// Исключаем кандидата в рамках столбца
	for i := 0; i < 9; i++ {
		if i != r {
			(*draftSheet)[i][c] = strings.Replace(draftSheet[i][c], value, "", -1)
		}
	}

	// начало блока
	sr := (r / 3) * 3
	sc := (c / 3) * 3

	// блок 3x3
	for br := 0; br < 3; br++ {
		for bc := 0; bc < 3; bc++ {
			rr := sr + br
			cc := sc + bc

			if rr == r && cc == c {
				continue
			}

			(*draftSheet)[rr][cc] = strings.ReplaceAll((*draftSheet)[rr][cc], value, "")
		}
	}
}

// Функция определения решения задачи
func Voids(task *[9][9]string) (state bool) {
	state = false
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			if task[r][c] == "0" {
				state = true
				return state
			}
		}
	}
	return state
}

// Этап 1. Заносим в черновик существующие значения и удаляем у соседей
func Init(draftSheet *[9][9]string, task *[9][9]string) {
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			if task[r][c] != "0" {
				Assign(draftSheet, task[r][c], r, c)
			}
		}
	}
}

// Этап 2. Шаг 1. Проверка на одиночек
func Singles(draftSheet *[9][9]string, task *[9][9]string) (state bool) {
	state = false
	changed := true

	for changed {
		changed = false

		for r := 0; r < 9; r++ {
			for c := 0; c < 9; c++ {

				// если клетка стала одиночной и ранее не зафиксированной
				if len(draftSheet[r][c]) == 1 && task[r][c] == "0" {

					value := draftSheet[r][c]
					task[r][c] = value

					Assign(draftSheet, value, r, c)
					changed = true
					state = true
				}
			}
		}
	}
	return state
}

// Этап 2. Шаг 2. Проверка на скрытых одиночек
func HiddenSingles(draftSheet *[9][9]string, task *[9][9]string) (state bool) {
	state = false
	changed := true

	for changed {
		changed = false

		// Поиск в строках
		for r := 0; r < 9; r++ {
			countMap := make(map[string]int)
			posMap := make(map[string]int)

			for c := 0; c < 9; c++ {
				if task[r][c] != "0" {
					continue
				}

				for i := 1; i <= 9; i++ {
					numStr := strconv.Itoa(i)
					if strings.Contains(draftSheet[r][c], numStr) {
						countMap[numStr]++
						posMap[numStr] = c
					}
				}
			}

			for i := 1; i <= 9; i++ {
				numStr := strconv.Itoa(i)
				if countMap[numStr] == 1 {
					col := posMap[numStr]
					if task[r][col] == "0" {
						state = true
						task[r][col] = numStr
						Assign(draftSheet, numStr, r, col)
						changed = true
					}
				}
			}
		}

		// Поиск в столбцах
		for c := 0; c < 9; c++ {
			countMap := make(map[string]int)
			posMap := make(map[string]int)

			for r := 0; r < 9; r++ {
				if task[r][c] != "0" {
					continue
				}

				for i := 1; i <= 9; i++ {
					numStr := strconv.Itoa(i)
					if strings.Contains(draftSheet[r][c], numStr) {
						countMap[numStr]++
						posMap[numStr] = r // запоминаем строку
					}
				}
			}

			for i := 1; i <= 9; i++ {
				numStr := strconv.Itoa(i)
				if countMap[numStr] == 1 {
					row := posMap[numStr]
					if task[row][c] == "0" {
						state = true
						task[row][c] = numStr
						Assign(draftSheet, numStr, row, c)
						changed = true
					}
				}
			}
		}

		// Поиск в блоках 3x3
		for block := 0; block < 9; block++ {
			startRow := (block / 3) * 3
			startCol := (block % 3) * 3

			countMap := make(map[string]int)
			posMap := make(map[string]int) // храним позицию как row*10 + col

			// Проходим по блоку 3x3
			for r := 0; r < 3; r++ {
				for c := 0; c < 3; c++ {
					row := startRow + r
					col := startCol + c

					if task[row][col] != "0" {
						continue
					}

					for i := 1; i <= 9; i++ {
						numStr := strconv.Itoa(i)
						if strings.Contains(draftSheet[row][col], numStr) {
							countMap[numStr]++
							posMap[numStr] = row*10 + col // кодируем позицию
						}
					}
				}
			}

			// Ищем hidden singles в блоке
			for i := 1; i <= 9; i++ {
				numStr := strconv.Itoa(i)
				if countMap[numStr] == 1 {
					pos := posMap[numStr]
					row := pos / 10
					col := pos % 10

					if task[row][col] == "0" {
						state = true
						task[row][col] = numStr
						Assign(draftSheet, numStr, row, col)
						changed = true
					}
				}
			}
		}

	}

	return state
}

// Проверка исходной задачи
func ValidateTask(task *[9][9]string) bool {

	// Допустимые значения
	valid := map[string]struct{}{
		"0": {},
		"1": {},
		"2": {},
		"3": {},
		"4": {},
		"5": {},
		"6": {},
		"7": {},
		"8": {},
		"9": {},
	}

	// Проверка допустимых значений
	for r := 0; r < 9; r++ {
		for c := 0; c < 9; c++ {
			if _, ok := valid[task[r][c]]; !ok {
				return false
			}
		}
	}

	// Проверка строк
	for r := 0; r < 9; r++ {
		seen := make(map[string]struct{})

		for c := 0; c < 9; c++ {
			value := task[r][c]

			if value == "0" {
				continue
			}

			if _, exists := seen[value]; exists {
				return false
			}

			seen[value] = struct{}{}
		}
	}

	// Проверка столбцов
	for c := 0; c < 9; c++ {
		seen := make(map[string]struct{})

		for r := 0; r < 9; r++ {
			value := task[r][c]

			if value == "0" {
				continue
			}

			if _, exists := seen[value]; exists {
				return false
			}

			seen[value] = struct{}{}
		}
	}

	// Проверка блоков 3x3
	for blockRow := 0; blockRow < 3; blockRow++ {
		for blockCol := 0; blockCol < 3; blockCol++ {

			seen := make(map[string]struct{})

			startRow := blockRow * 3
			startCol := blockCol * 3

			for r := startRow; r < startRow+3; r++ {
				for c := startCol; c < startCol+3; c++ {

					value := task[r][c]

					if value == "0" {
						continue
					}

					if _, exists := seen[value]; exists {
						return false
					}

					seen[value] = struct{}{}
				}
			}
		}
	}

	return true
}
