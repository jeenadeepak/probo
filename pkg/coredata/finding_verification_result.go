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

package coredata

import (
	"encoding"
	"fmt"
)

type FindingVerificationResult string

const (
	FindingVerificationResultEffective    FindingVerificationResult = "EFFECTIVE"
	FindingVerificationResultNotEffective FindingVerificationResult = "NOT_EFFECTIVE"
)

var (
	_ fmt.Stringer             = FindingVerificationResult("")
	_ encoding.TextMarshaler   = FindingVerificationResult("")
	_ encoding.TextUnmarshaler = (*FindingVerificationResult)(nil)
)

func FindingVerificationResults() []FindingVerificationResult {
	return []FindingVerificationResult{
		FindingVerificationResultEffective,
		FindingVerificationResultNotEffective,
	}
}

func (v FindingVerificationResult) IsValid() bool {
	switch v {
	case
		FindingVerificationResultEffective,
		FindingVerificationResultNotEffective:
		return true
	}

	return false
}

func (v FindingVerificationResult) String() string {
	return string(v)
}

func (v FindingVerificationResult) MarshalText() ([]byte, error) {
	return []byte(v.String()), nil
}

func (v *FindingVerificationResult) UnmarshalText(text []byte) error {
	val := FindingVerificationResult(text)
	if !val.IsValid() {
		return fmt.Errorf("invalid FindingVerificationResult value: %q", string(text))
	}

	*v = val

	return nil
}
