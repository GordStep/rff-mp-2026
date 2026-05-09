package bin_search_tree

import (
	"fmt"
	ds "source/pkg/data_struct"
)

type BinSearchTree struct {
	data ds.MyData

	left  *BinSearchTree
	right *BinSearchTree
}

func NewBinSearchTree(data ds.MyData) *BinSearchTree {
	return &BinSearchTree{
		data:  data,
		left:  nil,
		right: nil,
	}
}

func (bst *BinSearchTree) Len() int {
	if bst == nil {
		return 0
	}
	return 1 + bst.left.Len() + bst.right.Len()
}

func (bst *BinSearchTree) Minimum() *BinSearchTree {
	if bst.left == nil {
		return bst
	}
	return bst.left.Minimum()
}
func (bst *BinSearchTree) Maximum() *BinSearchTree {
	if bst.right == nil {
		return bst
	}
	return bst.right.Maximum()
}

func (node *BinSearchTree) PrintNode() {
	fmt.Print(node.data.ToString())
}

func (node *BinSearchTree) ToString() string {
	if node == nil {
		return "nil"
	}
	return node.data.ToString()
}

func (bst *BinSearchTree) BstInorderTraversal() {
	if bst != nil {
		bst.left.BstInorderTraversal()
		bst.PrintNode()
		fmt.Println()
		bst.right.BstInorderTraversal()
	}
}

func (bst *BinSearchTree) BstPreorderTraversal() {
	if bst != nil {
		bst.PrintNode()
		bst.left.BstPreorderTraversal()
		bst.right.BstPreorderTraversal()
	}
}

// Search
// Возвращает строковое представление узла
func (bst *BinSearchTree) Search(targetName string) (string, bool) {
	node, ok := bst.search(targetName)
	if ok {
		return node.ToString(), true
	}
	return "", false
}

/*
	Node search(x : Node, k : T):
   if x == null or k == x.key
      return x
   if k < x.key
      return search(x.left, k)
   else
      return search(x.right, k)
*/
// Приватная вспомогательная функция поиска
func (node *BinSearchTree) search(targetName string) (*BinSearchTree, bool) {
	if node == nil {
		return nil, false
	}
	if node.data.Name == targetName {
		return node, true
	}
	if targetName < node.data.Name {
		return node.left.search(targetName)
	}
	return node.right.search(targetName)
}

// func (bst *BinSearchTree) Search(targetName string) (string, bool) {
/*
		Node search(x : Node, k : T):
	   if x == null or k == x.key
	      return x
	   if k < x.key
	      return search(x.left, k)
	   else
	      return search(x.right, k)
*/
// 	targetNode, ok := bst.head.search(targetName)

// 	return targetNode.ToString(), ok
// }

func (node *BinSearchTree) Insert(data ds.MyData) *BinSearchTree {
	if node == nil {
		return NewBinSearchTree(data)
	} else if data.Name < node.data.Name {
		node.left = node.left.Insert(data)
	} else if data.Name > node.data.Name {
		node.right = node.right.Insert(data)
	} else {
		node.data.Phone = data.Phone // Заменяем существующее значение
	}
	return node
}

// Delete удаляет узел по имени.
// Возвращает нового потомка для родительского узла.

/*
Node delete(root : Node, z : T):               // корень поддерева, удаляемый ключ
  if root == null
    return root
  if z < root.key
    root.left = delete(root.left, z)
  else if z > root.key
    root.right = delete(root.right, z)
  else if root.left != null and root.right != null
    root.key = minimum(root.right).key
    root.right = delete(root.right, root.key)
  else
    if root.left != null
      root = root.left
    else if root.right != null
      root = root.right
    else
      root = null
  return root
*/

func (root *BinSearchTree) Delete(targetName string) *BinSearchTree {
	if root == nil {
		return nil
	}

	if targetName < root.data.Name {
		root.left = root.left.Delete(targetName)
	} else if targetName > root.data.Name {
		root.right = root.right.Delete(targetName)
	} else if root.left != nil && root.right != nil {
		temp := root.right.Minimum()
		root.data.Name = root.right.Minimum().data.Name
		root.data.Phone = root.right.Minimum().data.Phone

		// strcpy(root->name, bst_minimum(root->right)->name);
		// strcpy(root->phone, bst_minimum(root->right)->phone);
		root.right = root.right.Delete(temp.data.Name)
	} else {
		if root.left != nil {
			return root.left
		} else if root.right != nil {
			return root.right
		} else {
			return nil
		}
	}
	return root
}

func (bst *BinSearchTree) PrintAll(depth int) {
	if bst == nil {
		return
	}

	bst.right.PrintAll(depth + 1)

	for i := 0; i < depth; i++ {
		fmt.Printf("\t")
	}
	bst.PrintNode()
	bst.left.PrintAll(depth + 1)
}
