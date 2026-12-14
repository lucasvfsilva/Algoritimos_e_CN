package main

import "fmt"

type BstNode struct {
	left   *BstNode
	value  int
	right  *BstNode
	bf     int
	height int
}

func NewNode(value int) *BstNode {
	return &BstNode{value: value}
}

func (root *BstNode) UpdateProperties() {
	hLeft, hRight := -1, -1
	if root.left != nil {
		hLeft = root.left.height
	}
	if root.right != nil {
		hRight = root.right.height
	}
	root.height = 1 + max(hLeft, hRight)
	root.bf = hRight - hLeft
}

func (root *BstNode) RotRight() *BstNode {
	newRoot := root.left
	root.left = newRoot.right
	newRoot.right = root
	root.UpdateProperties()
	newRoot.UpdateProperties()
	return newRoot
}

func (root *BstNode) RotLeft() *BstNode {
	newRoot := root.right
	root.right = newRoot.left
	newRoot.left = root
	root.UpdateProperties()
	newRoot.UpdateProperties()
	return newRoot
}

func (root *BstNode) RebalanceLeftLeft() *BstNode {
	return root.RotRight()
}

func (root *BstNode) RebalanceLeftNeutral() *BstNode {
	return root.RotRight()
}

func (root *BstNode) RebalanceLeftRight() *BstNode {
	root.left = root.left.RotLeft()
	return root.RotRight()
}

func (root *BstNode) RebalanceRightRight() *BstNode {
	return root.RotLeft()
}

func (root *BstNode) RebalanceRightNeutral() *BstNode {
	return root.RotLeft()
}

func (root *BstNode) RebalanceRightLeft() *BstNode {
	root.right = root.right.RotRight()
	return root.RotLeft()
}

func (root *BstNode) Rebalance() *BstNode {
	if root.bf == -2 {
		if root.left.bf == -1 {
			return root.RebalanceLeftLeft()
		} else if root.left.bf == 0 {
			return root.RebalanceLeftNeutral()
		} else {
			return root.RebalanceLeftRight()
		}
	} else if root.bf == 2 {
		if root.right.bf == 1 {
			return root.RebalanceRightRight()
		} else if root.right.bf == 0 {
			return root.RebalanceRightNeutral()
		} else {
			return root.RebalanceRightLeft()
		}
	}
	return root
}

func (root *BstNode) Add(value int) *BstNode {
	if value <= root.value {
		if root.left == nil {
			root.left = NewNode(value)
		} else {
			root.left = root.left.Add(value)
		}
	} else {
		if root.right == nil {
			root.right = NewNode(value)
		} else {
			root.right = root.right.Add(value)
		}
	}
	root.UpdateProperties()
	return root.Rebalance()
}

func (root *BstNode) Max() int {
	if root.right == nil {
		return root.value
	}
	return root.right.Max()
}

func (root *BstNode) Remove(value int) *BstNode {
	if root == nil {
		return nil
	}
	if value < root.value {
		root.left = root.left.Remove(value)
	} else if value > root.value {
		root.right = root.right.Remove(value)
	} else {
		if root.left == nil && root.right == nil {
			return nil
		} else if root.left != nil && root.right == nil {
			return root.left
		} else if root.left == nil && root.right != nil {
			return root.right
		} else {
			maxEsq := root.left.Max()
			root.value = maxEsq
			root.left = root.left.Remove(maxEsq)
		}
	}
	root.UpdateProperties()
	return root.Rebalance()
}

func (root *BstNode) Search(value int) bool {
	if root == nil {
		return false
	}
	if value == root.value {
		return true
	} else if value < root.value {
		return root.left.Search(value)
	}
	return root.right.Search(value)
}

func (root *BstNode) IsAVL() bool {
	if root == nil {
		return true
	}
	if root.bf <= -2 || root.bf >= 2 {
		return false
	}
	return root.left.IsAVL() && root.right.IsAVL()
}

func (root *BstNode) String(letras bool) string {
	if root == nil {
		return "-"
	}
	v := fmt.Sprint(root.value)
	if letras {
		v = string(rune(root.value))
	}
	if root.left == nil && root.right == nil {
		return v
	}
	return v + "(" + root.left.String(letras) + ", " + root.right.String(letras) + ")"
}
