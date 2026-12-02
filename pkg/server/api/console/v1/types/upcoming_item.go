// Copyright (c) 2026 Probo Inc <hello@probo.com>.
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in
// all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package types

import (
	"fmt"

	"go.probo.inc/probo/pkg/coredata"
	"go.probo.inc/probo/pkg/probo"
)

func NewUpcomingItemList(items *probo.UpcomingItems) *UpcomingItemList {
	list := &UpcomingItemList{
		Items:  make([]*UpcomingItem, 0, len(items.Items)),
		Capped: items.Capped,
	}

	for _, item := range items.Items {
		list.Items = append(list.Items, NewUpcomingItem(item))
	}

	return list
}

func NewUpcomingItem(item *probo.UpcomingItem) *UpcomingItem {
	return &UpcomingItem{
		Type:   item.Type,
		Date:   item.Date,
		Title:  item.Title,
		Status: item.Status,
		Record: newUpcomingItemRecord(item.Record),
	}
}

func newUpcomingItemRecord(record any) Node {
	switch record := record.(type) {
	case *coredata.Task:
		return NewTask(record)
	case *coredata.InternalControl:
		return NewInternalControl(record)
	case *coredata.Obligation:
		return NewObligation(record)
	case *coredata.Finding:
		return NewFinding(record)
	case *coredata.ProcessingActivity:
		return NewProcessingActivity(record)
	case *coredata.AiSystem:
		return NewAiSystem(record)
	case *coredata.Document:
		return NewDocument(record)
	}

	panic(fmt.Sprintf("unsupported upcoming item record %T", record))
}
