// дисклеймер : я знаю, что логичнее и быстрее решать через массивы
// но тк на занятиях о них Вы ещё не говорили, я пошла через switch))))

package main

import "fmt"

func beautifulconclusion(num int) string {
	if num == 0 {
		return "ноль"
	}

	// макс. число = 12306, оно меньше 12307 и кратно 7, значит, 12306 * 39 = 479 934. Округлим до 480 000.

	var beautifulstring string

	//для сотен тысяч

	if num >= 100000 {
		hundthousands := num / 100000
		num = num % 100000
		switch hundthousands {
		case 1:
			beautifulstring = "Сто "
		case 2:
			beautifulstring = "Двести "
		case 3:
			beautifulstring = "Триста "
		case 4:
			beautifulstring = "Четыреста "

		}
	}

	if num > 10000 {
		thousands := num / 1000
		num = num % 1000
		if thousands >= 10 && thousands <= 19 {
			switch thousands {
			case 10:
				beautifulstring += "Десять "
			case 11:
				beautifulstring += "Одиннадцать "
			case 12:
				beautifulstring += "Двенадцать "
			case 13:
				beautifulstring += "Тринадцать "
			case 14:
				beautifulstring += "Четырнадцать "
			case 15:
				beautifulstring += "Пятнадцать "
			case 16:
				beautifulstring += "Шестнадцать "
			case 17:
				beautifulstring += "Семнадцать "
			case 18:
				beautifulstring += "Восемнадцать "
			case 19:
				beautifulstring += "Девятнадцать "

			}
			beautifulstring += "тысяч "
		} else {
			tenten := thousands / 10
			ten := thousands % 10
			switch tenten {
			case 2:
				beautifulstring += "двадцать "
			case 3:
				beautifulstring += "тридцать "
			case 4:
				beautifulstring += "сорок "
			case 5:
				beautifulstring += "пятьдесят "
			case 6:
				beautifulstring += "шестьдесят "
			case 7:
				beautifulstring += "семьдесят "
			case 8:
				beautifulstring += "восемьдесят "
			case 9:
				beautifulstring += "девяносто "
			}

			if ten > 0 {
				switch ten {
				case 1:
					beautifulstring += "одна "
				case 2:
					beautifulstring += "две "
				case 3:
					beautifulstring += "три "
				case 4:
					beautifulstring += "четыре "
				case 5:
					beautifulstring += "пять "
				case 6:
					beautifulstring += "шесть "
				case 7:
					beautifulstring += "семь "
				case 8:
					beautifulstring += "восемь "
				case 9:
					beautifulstring += "девять "
				}
			}

			if ten == 1 {
				beautifulstring += "тысяча "
			} else if ten >= 2 && ten <= 4 {
				beautifulstring += "тысячи "
			} else {
				beautifulstring += "тысяч "

			}

		}
	} else if num >= 1000 {
		thousands := num / 1000
		num = num % 1000
		switch thousands {
		case 1:
			beautifulstring += "одна тысяча "
		case 2:
			beautifulstring += "две тысячи "
		case 3:
			beautifulstring += "три тысячи "
		case 4:
			beautifulstring += "четыре тысячи "
		case 5:
			beautifulstring += "пять тысяч "
		case 6:
			beautifulstring += "шесть тысяч "
		case 7:
			beautifulstring += "семь тысяч "
		case 8:
			beautifulstring += "восемь тысяч "
		case 9:
			beautifulstring += "девять тысяч "
		}

	}

	if num >= 100 {
		hundreds := num / 100
		num = num % 100
		switch hundreds {
		case 1:
			beautifulstring += "сто "
		case 2:
			beautifulstring += "двести "
		case 3:
			beautifulstring += "триста "
		case 4:
			beautifulstring += "четыреста "
		case 5:
			beautifulstring += "пятьсот "
		case 6:
			beautifulstring += "шестьсот "
		case 7:
			beautifulstring += "семьсот "
		case 8:
			beautifulstring += "восемьсот "
		case 9:
			beautifulstring += "девятьсот "

		}
	}
	if num >= 20 {
		tten := num / 10
		ed := num % 10
		switch tten {
		case 2:
			beautifulstring += "двадцать "
		case 3:
			beautifulstring += "тридцать "
		case 4:
			beautifulstring += "сорок "
		case 5:
			beautifulstring += "пятьдесят "
		case 6:
			beautifulstring += "шестьдесят "
		case 7:
			beautifulstring += "семьдесят "
		case 8:
			beautifulstring += "восемьдесят "
		case 9:
			beautifulstring += "девяносто "

		}
		switch ed {
		case 1:
			beautifulstring += "один"
		case 2:
			beautifulstring += "два"
		case 3:
			beautifulstring += "три"
		case 4:
			beautifulstring += "четыре"
		case 5:
			beautifulstring += "пять"
		case 6:
			beautifulstring += "шесть"
		case 7:
			beautifulstring += "семь"
		case 8:
			beautifulstring += "восемь"
		case 9:
			beautifulstring += "девять"
		}
	} else if num >= 10 {
		switch num {
		case 10:
			beautifulstring += "десять"
		case 11:
			beautifulstring += "одиннадцать"
		case 12:
			beautifulstring += "двенадцать"
		case 13:
			beautifulstring += "тринадцать"
		case 14:
			beautifulstring += "четырнадцать"
		case 15:
			beautifulstring += "пятнадцать"
		case 16:
			beautifulstring += "шестнадцать"
		case 17:
			beautifulstring += "семнадцать"
		case 18:
			beautifulstring += "восемнадцать"
		case 19:
			beautifulstring += "девятнадцать"
		}
	} else if num > 0 {
		switch num {
		case 1:
			beautifulstring += "один"
		case 2:
			beautifulstring += "два"
		case 3:
			beautifulstring += "три"
		case 4:
			beautifulstring += "четыре"
		case 5:
			beautifulstring += "пять"
		case 6:
			beautifulstring += "шесть"
		case 7:
			beautifulstring += "семь"
		case 8:
			beautifulstring += "восемь"
		case 9:
			beautifulstring += "девять"
		}
	}

	return beautifulstring
}

func main() {
	var i int
	fmt.Scan(&i)

	if i == 0 {
		fmt.Println("Вы ввели либо нецелое число, либо 0. Будем считать, что i = 0.")
	}

	if i > 12307 {
		fmt.Println("Вы ввели слишком большое число.")
		return
	}

	for i < 12307 {
		if i < 0 {
			i *= -1
		} else if i%7 == 0 {
			i *= 39
		} else if i%9 == 0 {
			i *= 13
			i += 1
			continue
		} else {
			i += 2
			i *= 3
		}

		if i%13 == 0 && i%9 == 0 {
			fmt.Println("service error")
			return
		} else {
			i += 1
		}
	}

	fmt.Printf("Результат работы программы : %d\n", i)
	fmt.Println(beautifulconclusion(i))
}
