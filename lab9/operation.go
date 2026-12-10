package main

import "slices"

type OpType int

const (
	Ins OpType = iota
	Del
	Noop
)

type Operatie struct {
	Tip      OpType
	Pos      int
	Char     rune
	ClientID int
}

func IT(o1, o2 Operatie) Operatie {
	switch {
	case o1.Tip == Noop || o2.Tip == Noop:
		return o1
	case o1.Tip == Ins && o2.Tip == Ins:
		return itInsIns(o1, o2)
	case o1.Tip == Ins && o2.Tip == Del:
		return itInsDel(o1, o2)
	case o1.Tip == Del && o2.Tip == Ins:
		return itDelIns(o1, o2)
	default:
		return itDelDel(o1, o2)
	}
}

func itInsIns(o1, o2 Operatie) Operatie {
	if o2.Pos < o1.Pos || (o2.Pos == o1.Pos && o2.ClientID < o1.ClientID) {
		o1.Pos++
	}
	return o1
}

func itInsDel(o1, o2 Operatie) Operatie {
	if o2.Pos < o1.Pos {
		o1.Pos--
	}
	return o1
}

func itDelIns(o1, o2 Operatie) Operatie {
	if o2.Pos <= o1.Pos {
		o1.Pos++
	}
	return o1
}

func itDelDel(o1, o2 Operatie) Operatie {
	if o2.Pos < o1.Pos {
		o1.Pos--
	} else if o2.Pos == o1.Pos {
		return Operatie{Tip: Noop, ClientID: o1.ClientID}
	}
	return o1
}

func aplica(doc []rune, op Operatie) []rune {
	switch op.Tip {
	case Ins:
		return slices.Insert(doc, op.Pos, op.Char)
	case Del:
		return slices.Delete(doc, op.Pos, op.Pos+1)
	default:
		return doc
	}
}
