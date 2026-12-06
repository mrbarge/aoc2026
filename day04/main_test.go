package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("day04", func() {

	DescribeTable("testing part one",
		func(input []int, result []int) {
			r, err := partOne(input)
			Expect(r).To(Equal(result))
			Expect(err).To(BeNil())
		},
		//Entry("test", []int{2, 2, 1, 4, 4, 4, 3, 3, 3, 3}, []int{3, 4, 2, 1}),
	)
	DescribeTable("testing part two",
		func(input []int, result []int) {
			r, err := partTwo(input)
			Expect(r).To(Equal(result))
			Expect(err).To(BeNil())
		},
		//Entry("test", []int{2, 2, 1, 4, 4, 4, 3, 3, 3, 3}, []int{3, 4, 2, 1}),
	)

})
