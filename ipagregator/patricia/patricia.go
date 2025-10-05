package patricia

import (
	"fmt"
	"log/slog"
	"net/netip"
)

type Node struct {
	prefix      netip.Prefix
	left, right *Node
	leaf        bool
}

type Patricia struct {
	root *Node
}

func (t *Patricia) Insert(ip netip.Addr) {
	if !ip.Is4() {
		slog.Warn("only ipv4 supported, skipping", "ip", ip)
		return
	}
	p := netip.PrefixFrom(ip, 32)
	t.root = insertAndAggregate(t.root, p)
}

func insertAndAggregate(n *Node, p netip.Prefix) *Node {
	if n == nil {
		return &Node{prefix: p, leaf: true}
	}

	// Если нода уже содержит префикс
	if n.prefix == p {
		n.leaf = true
		return n
	}

	// Если существующая нода покрывает новый префикс
	if n.prefix.Overlaps(p) {

		// Выбираем ветку древа на основе бита
		bit := prefixBit(p, n.prefix.Bits())
		if bit == 0 {
			n.left = insertAndAggregate(n.left, p)
		} else {
			n.right = insertAndAggregate(n.right, p)
		}
	} else {
		// Если нода не покрывает новый префикс, то создаём
		common := commonPrefix(n.prefix, p)
		parent := &Node{prefix: common}
		bit := prefixBit(p, common.Bits())
		if bit == 0 {
			parent.left = &Node{prefix: p, leaf: true}
			parent.right = n
		} else {
			parent.right = &Node{prefix: p, leaf: true}
			parent.left = n
		}
		n = parent
	}

	// Пробуем агрегировать дочерние ноды
	if n.left != nil && n.right != nil && n.left.leaf && n.right.leaf {
		/*	if n.left.prefix.Bits() == 32 && n.right.prefix.Bits() == 32 {
			// Если обе ноды /32, о агрегируем
			n.left, n.right = nil, nil
			n.leaf = true
		} else */if n.left.prefix.Bits() == n.prefix.Bits()+1 && n.right.prefix.Bits() == n.prefix.Bits()+1 {
			// Если обе дочерние ноды точно покрывают родителя
			n.left, n.right = nil, nil
			n.leaf = true
		}
	}

	return n
}

func (t *Patricia) Lookup(ip netip.Addr) bool {
	return lookupNode(t.root, ip)
}

func lookupNode(n *Node, ip netip.Addr) bool {
	if n == nil || !n.prefix.Contains(ip) {
		return false
	}
	if n.leaf {
		return true
	}
	return lookupNode(n.left, ip) || lookupNode(n.right, ip)
}

// Получаем бит с позиции i из префикса сети p.
func prefixBit(p netip.Prefix, i int) (prefBit int) {
	addr := p.Addr().As4()
	// Выбираем i/8 байт из addr,
	// затем сдвигаем вправо на позицию бита внутри байта (7 - (i % 8))
	// после фильтруем по маске & 1
	prefBit = int((addr[i/8] >> (7 - (i % 8))) & 1)
	return prefBit
}

// Находим наиболее длинный общий префикс для двух данных префиксов.
func commonPrefix(a, b netip.Prefix) netip.Prefix {
	addrA := a.Addr().As4()
	addrB := b.Addr().As4()
	bits := 0
	for i := 0; i < 32; i++ {
		// Побитовые операции аналогично см. prefixBit
		bitA := (addrA[i/8] >> (7 - (i % 8))) & 1
		bitB := (addrB[i/8] >> (7 - (i % 8))) & 1
		if bitA != bitB {
			break
		}
		bits++
	}

	return netip.PrefixFrom(a.Addr(), bits)
}

// Получаем все префиксы из древа в слайс
func (t *Patricia) GetPrefixes(dest *[]netip.Prefix) {
	collectPrefixes(t.root, dest)
}

func collectPrefixes(n *Node, dest *[]netip.Prefix) {
	if n == nil {
		return
	}
	if n.leaf {
		*dest = append(*dest, n.prefix)
		return
	}

	collectPrefixes(n.left, dest)
	collectPrefixes(n.right, dest)
}

func (t *Patricia) GetPrefixesChan(buffer int) <-chan netip.Prefix {
	ch := make(chan netip.Prefix, buffer)

	go func(ch chan netip.Prefix) {
		collectPrefixesToChannel(t.root, ch)
		close(ch)
	}(ch)

	return ch
}

func collectPrefixesToChannel(n *Node, ch chan netip.Prefix) {
	if n == nil {
		return
	}
	if n.leaf {
		ch <- n.prefix
		return
	}

	collectPrefixesToChannel(n.left, ch)
	collectPrefixesToChannel(n.right, ch)
}

// Агрегируем дерево до заданного лимита
func (t *Patricia) AggregateToLimit(limit uint64) {
	for {
		leaves := countLeaves(t.root)
		if leaves <= limit {
			slog.Info("aggregation complete", "leaves", leaves, "limit", limit)
			break
		}
		slog.Info(fmt.Sprintf("iteration aggregation to limit %d, now %d", limit, leaves))
		collapseToLimit(t.root, &leaves, limit)
	}
}

func collapseToLimit(n *Node, currentCount *uint64, maxLeaves uint64) {
	if n == nil || *currentCount <= maxLeaves {
		return
	}

	// Если обе дочерние ноды являются листами
	if n.left != nil && n.right != nil && n.left.leaf && n.right.leaf {
		// Агрегируем в одну
		n.leaf = true
		n.left, n.right = nil, nil
		*currentCount--
		return
	}

	collapseToLimit(n.left, currentCount, maxLeaves)
	collapseToLimit(n.right, currentCount, maxLeaves)
}

func countLeaves(n *Node) uint64 {
	if n == nil {
		return 0
	}
	if n.leaf {
		return 1
	}
	return countLeaves(n.left) + countLeaves(n.right)
}
