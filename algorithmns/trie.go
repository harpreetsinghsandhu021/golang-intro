package algorithmns

import (
	"fmt"
	"sort"
	"strings"
)

type TrieNode struct {
	children    map[rune]*TrieNode
	isEndOfWord bool
}

type Trie struct {
	root *TrieNode
}

func ConstructorTrie() Trie {
	node := &TrieNode{
		children:    make(map[rune]*TrieNode),
		isEndOfWord: false,
	}
	return Trie{
		root: node,
	}
}

func (trie *Trie) Insert(word string) {
	node := trie.root

	for _, char := range word {
		if node.children[char] == nil {
			node.children[char] = &TrieNode{
				children:    make(map[rune]*TrieNode),
				isEndOfWord: false,
			}
		}
		node = node.children[char]
	}

	node.isEndOfWord = true
}

func (trie *Trie) Search(word string) bool {
	node := trie.root

	for _, char := range word {
		if node.children[char] == nil {
			return false
		}

		node = node.children[char]
	}

	return node.isEndOfWord
}

func (trie *Trie) StartsWith(prefix string) bool {
	node := trie.root

	for _, char := range prefix {
		if node.children[char] == nil {
			return false
		}
		node = node.children[char]
	}

	return true
}

func (trie *Trie) PrintTrie() string {
	var result strings.Builder
	trie.printTrieNode(trie.root, 0, &result)
	return result.String()
}

func (trie *Trie) printTrieNode(node *TrieNode, level int, result *strings.Builder) {
	if node == nil {
		return
	}

	indent := strings.Repeat("  ", level)

	if level == 0 {
		result.WriteString("Root\n")
	}

	// Sort keys for consistent output
	var keys []rune
	for k := range node.children {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		return keys[i] < keys[j]
	})

	for _, k := range keys {
		child := node.children[k]
		result.WriteString(fmt.Sprintf("%s└─ '%c' (EndOfWord: %t)\n",
			indent, k, child.isEndOfWord))
		trie.printTrieNode(child, level+1, result)
	}
}
