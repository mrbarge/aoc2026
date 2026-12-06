package main

import (
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
)

var _ = Describe("day02", func() {

	DescribeTable("part one",
		func(program string, distance int) {
			r, err := partOne(program)
			Expect(err).To(BeNil())
			Expect(r).To(Equal(distance))
		},
		Entry("test1", "roygbv", 11),
		Entry("test2", "vbgyor", 30),
		Entry("test2", "vvvvvv", 35),
	)

	DescribeTable("part two",
		func(program string, distance int) {
			r, err := partTwo(program)
			Expect(err).To(BeNil())
			Expect(r).To(Equal(distance))
		},
		Entry("test1", "vrvbvg", 33),
		Entry("test2", "groovyyoyo", 55),
		Entry("test3", "roygbvroygbvroygbv", 103),
	)

})
