package main

type DLNode struct {
	freq       int
	key, value int
	prev, next *DLNode
}

type DList struct {
	head, tail *DLNode
}

func (dl *DList) isEmpty() bool {
	return dl.head.next == dl.tail
}

func NewDList() *DList {
	dl := &DList{
		head: new(DLNode),
		tail: new(DLNode),
	}
	dl.head.next = dl.tail
	dl.tail.prev = dl.head

	return dl
}

type LFUCache struct {
	capacity int
	minFreq  int
	cache    map[int]*DLNode // 支持 O(1) 查找
	freqList map[int]*DList  // 每一个频率对应一个带头尾指针的双向链表
}

func Constructor(capacity int) LFUCache {
	return LFUCache{
		capacity: capacity,
		cache:    make(map[int]*DLNode),
		freqList: make(map[int]*DList),
		minFreq:  1,
	}
}

func (this *LFUCache) Get(key int) int {
	node, exists := this.cache[key]
	if !exists { // 没有该 key
		return -1
	}

	// 有该 key
	// 将对应链表节点移到高一级频率的链表表头
	node.freq++
	this.moveToHead(node)
	// 先前对应的频率链表可能会变空，这时也要删除频率链表的映射
	if this.freqList[node.freq-1].isEmpty() {
		delete(this.freqList, node.freq-1)
		// 如果空的刚好是最小频率对应链表，更新最小频率
		if node.freq-1 == this.minFreq {
			this.minFreq++
		}
	}

	// 返回 value
	return node.value
}

func (this *LFUCache) Put(key int, value int) {
	node, exists := this.cache[key]
	if !exists { // 新 key，创建频率为1的新节点，放入频率1对应链表
		newNode := &DLNode{
			freq:  1,
			key:   key,
			value: value,
		}
		this.addToHead(newNode)
		this.cache[key] = newNode
		if len(this.cache) > this.capacity { // 超出容量
			// 淘汰最小频率链表中的尾节点
			remove := this.removeTail()
			// 删除映射
			delete(this.cache, remove.key)
			// 对应的频率链表可能会变空，这时也要删除频率链表的映射
			if this.freqList[remove.freq].isEmpty() {
				delete(this.freqList, remove.freq)
			}
		}

		// 更新最小频率
		this.minFreq = 1
		return
	}

	// 老 key，修改节点值，并将其移到高一级频率的链表表头
	node.value = value
	node.freq++
	this.moveToHead(node)
	// 先前对应的频率链表可能会变空，这时也要删除频率链表的映射
	if this.freqList[node.freq-1].isEmpty() {
		delete(this.freqList, node.freq-1)
		if node.freq-1 == this.minFreq {
			this.minFreq++
		}
	}
}

func (this *LFUCache) moveToHead(node *DLNode) {
	this.removeNode(node)
	this.addToHead(node)
}

func (this *LFUCache) removeNode(node *DLNode) {
	node.prev.next = node.next
	node.next.prev = node.prev
}

func (this *LFUCache) addToHead(node *DLNode) {
	if _, exists := this.freqList[node.freq]; !exists { // 不存在，创建新的频率链表
		this.freqList[node.freq] = NewDList()
	}

	fl := this.freqList[node.freq]
	node.next = fl.head.next
	node.prev = fl.head
	fl.head.next.prev = node
	fl.head.next = node
}

func (this *LFUCache) removeTail() *DLNode {
	node := this.freqList[this.minFreq].tail.prev
	this.removeNode(node)

	return node
}
