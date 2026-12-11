package search

type Output struct {
	Count int
	First int
}

func NaiveSearch(signatures [][]byte, data []byte) []Output {
	n := len(data) // Длина данных
	var count int
	var first int
	var output []Output
	for i := 0; i < len(signatures); i++ {
		m := len(signatures[i])
		first = -1
		count = 0
		for j := 0; j+m <= n; j++ {
			k := 0
			for k < m && data[j+k] == signatures[i][k] {
				k++
			}
			if k == m {
				count++
				if first == -1 {
					first = j
				}
			}
		}
		output = append(output, Output{Count: count, First: first})
	}
	return output
}

type Node struct {
	next [256]int // переходы по байтам (-1 нет ребра)
	link int      // суффиксная ссылка
	out  int      // ссылка на выход (-1 нет)
	term []int    // номера сигнатур, которые заканчиваются здесь
}

type AC struct {
	nodes  []Node
	sigLen []int // длина сигнатуры по ёё номеру
}

func NewAC() *AC {
	ac := &AC{}
	ac.nodes = append(ac.nodes, Node{link: -1, out: -1})
	for i := 0; i < 256; i++ {
		ac.nodes[0].next[i] = -1
	}
	return ac
}

func (ac *AC) Add(sig []byte, id int) {
	v := 0
	for _, c := range sig {
		if ac.nodes[v].next[c] == -1 {
			ac.nodes = append(ac.nodes, Node{link: -1, out: -1})
			for i := 0; i < 256; i++ {
				ac.nodes[len(ac.nodes)-1].next[i] = -1 // заполняем массив добавленного элемента нулями
			}
			ac.nodes[v].next[c] = len(ac.nodes) - 1
		}
		v = ac.nodes[v].next[c]
	}
	ac.nodes[v].term = append(ac.nodes[v].term, id)
}

func (ac *AC) Build() {
	queue := make([]int, 0, len(ac.nodes))
	for c := 0; c < 256; c++ {
		u := ac.nodes[0].next[c]
		if u != -1 {
			ac.nodes[u].link = 0
			ac.nodes[u].out = -1
			queue = append(queue, u)
		}
	}

	for head := 0; head < len(queue); head++ {
		v := queue[head]

		if len(ac.nodes[ac.nodes[v].link].term) > 0 {
			ac.nodes[v].out = ac.nodes[v].link
		} else {
			ac.nodes[v].out = ac.nodes[ac.nodes[v].link].out
		}

		for c := 0; c < 256; c++ {
			u := ac.nodes[v].next[c]
			if u == -1 {
				continue
			}

			p := ac.nodes[v].link
			for p != 0 && ac.nodes[p].next[c] == -1 {
				p = ac.nodes[p].link
			}
			if ac.nodes[p].next[c] != -1 && ac.nodes[p].next[c] != u {
				ac.nodes[u].link = ac.nodes[p].next[c]
			} else {
				ac.nodes[u].link = 0
			}
			queue = append(queue, u)
		}
	}
}

func ACSearch(signatures [][]byte, data []byte) []Output {
	ac := NewAC()
	ac.sigLen = make([]int, len(signatures))
	for i, sig := range signatures {
		ac.sigLen[i] = len(sig)
		ac.Add(sig, i)
	}
	ac.Build()

	count := make([]int, len(signatures))
	first := make([]int, len(signatures))
	for i := range first {
		first[i] = -1
	}

	v := 0
	for pos := 0; pos < len(data); pos++ {
		c := data[pos]
		for v != 0 && ac.nodes[v].next[c] == -1 { // пока нет ребка - откат по суф ссылкам
			v = ac.nodes[v].link
		}
		if ac.nodes[v].next[c] != -1 {
			v = ac.nodes[v].next[c]
		}

		for u := v; u != -1; u = ac.nodes[u].out {
			for _, id := range ac.nodes[u].term {
				count[id]++
				if first[id] == -1 {
					first[id] = pos - ac.sigLen[id] + 1
				}
			}
		}
	}
	out := make([]Output, len(signatures))
	for i := range out {
		out[i] = Output{Count: count[i], First: first[i]}
	}
	return out
}

func hashPref(data []byte) []int {
	pi := make([]int, len(data))
	j, i := 0, 1
	for i < len(data) {
		if data[i] == data[j] {
			pi[i] = j + 1
			i++
			j++
		} else if j == 0 {
			pi[i] = 0
			i++
		} else {
			j = pi[j-1]
		}
	}
	return pi
}

func KMP(data []byte, signature []byte) Output {
	j := 0
	pi := hashPref(signature)
	first := -1
	var count int
	for i := 0; i < len(data); i++ {
		for j > 0 && data[i] != signature[j] {
			j = pi[j-1]
		}
		if data[i] == signature[j] {
			j++
		}
		if j == len(signature) {
			count++
			if first == -1 {
				first = i - len(signature) + 1
			}
			j = pi[j-1]
		}

	}
	return Output{First: first, Count: count}
}
