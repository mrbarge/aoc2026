package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("day01", func() {

	DescribeTable("testing sorting by occurrences",
		func(input []int, result []int) {
			k := sortOccurrences(input)
			Expect(k).To(Equal(result))
		},
		Entry("test", []int{2, 2, 1, 4, 4, 4, 3, 3, 3, 3}, []int{3, 4, 2, 1}),
		Entry("test", []int{2, 1, 4, 3}, []int{2, 1, 4, 3}),
	)
})
