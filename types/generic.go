// Copyright 2020 NLP Odyssey Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package types

import (
	"fmt"
	"strings"
)

type GenericObjectClass struct{}

var _ Callable = &GenericObjectClass{}

func (o *GenericObjectClass) Call(args ...Object) (Object, error) {
	fmt.Printf("GenericObjectClass.Call(")
	for _, a := range args {
		fmt.Printf("(%T) %v, ", a, a)
	}
	fmt.Printf(")\n")
	return &GenericObject{}, nil
}

func (*GenericObjectClass) JSON(*strings.Builder) {
	panic("can't serialize GenericObjectClass to JSON")
}

type GenericObject struct {
	dict Dict
}

func (o *GenericObject) PyDictSet(key, value Object) error {
	return o.dict.Set(key, value)
}

func (o *GenericObject) JSON(b *strings.Builder) {
	o.dict.JSON(b)
}
