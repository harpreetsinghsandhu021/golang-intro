package algorithmns

type WordDictionaryNode struct {
	children    map[rune]*WordDictionaryNode
	isEndOfWord bool
}

type WordDictionary struct {
	root *WordDictionaryNode
}

func Constructor() WordDictionary {
	node := &WordDictionaryNode{
		children:    make(map[rune]*WordDictionaryNode),
		isEndOfWord: false,
	}
	return WordDictionary{
		root: node,
	}
}

func (wd *WordDictionary) AddWord(word string) {
	node := wd.root

	for _, char := range word {
		if node.children[char] == nil {
			node.children[char] = &WordDictionaryNode{
				children:    make(map[rune]*WordDictionaryNode),
				isEndOfWord: false,
			}
		}

		node = node.children[char]
	}

	node.isEndOfWord = true
}

func (wd *WordDictionary) Search(word string) bool {
	node := wd.root

	return SearchRecursive(word, 0, node)
}

func SearchRecursive(word string, index int, node *WordDictionaryNode) bool {
	if len(word) == index {
		return node.isEndOfWord
	}

	char := word[index]

	if char == '.' {
		for key, _ := range node.children {
			if SearchRecursive(word, index+1, node.children[key]) {
				return true
			}
		}

		return false
	} else {
		if node.children[rune(char)] != nil {
			return SearchRecursive(word, index+1, node.children[rune(char)])
		} else {
			return false
		}
	}
}
