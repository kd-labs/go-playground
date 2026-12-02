package main

import (
	"log"
	"math"
	"slices"
	"sort"
	"strconv"
	"strings"
)

func scoreOfString(str string) int {
	i := 1
	var score, tmp int
	for {
		if i == len(str) {
			break
		}
		tmp = int(str[i]) - int(str[i-1])
		if tmp < 0 {
			tmp = -1 * tmp
		}
		score += tmp
		i++
	}
	return score
}

func main() {
	logger := log.Default()
	logger.Println("Running main...")
}

func getConcatenation(nums []int) []int {
	l := len(nums)
	res := make([]int, 2*l, 2*l)
	for i := 0; i < l; i++ {
		res[i] = nums[i]
		res[i+l] = nums[i]
	}
	return res
}

func isAnagram(s string, t string) bool {
	if len(s) != len(t) {
		return false
	}
	htable := make(map[rune]int)

	for _, r := range s {
		htable[r] = htable[r] + 1
	}
	for _, r := range t {
		if val, exists := htable[r]; !exists {
			return false
		} else {
			val = val - 1
			if val == 0 {
				delete(htable, r)
			} else {
				htable[r] = val
			}
		}
	}

	return len(htable) == 0
}

func replaceElements(arr []int) []int {
	lgst := -1
	res := make([]int, len(arr))
	i := len(arr) - 1
	for i >= 0 {
		res[i] = lgst
		lgst = max(lgst, arr[i])
		i = i - 1
	}

	return res
}

func appendCharacters(s string, t string) int {
	var i, idx int
	for _, r := range t {
		if idx = strings.IndexRune(s, r); idx == -1 {
			break
		}
		s = s[idx+1:]
		i++
	}
	return len(t) - i
}

type ErrorBucket string

const (
	BucketSVC ErrorBucket = "SVC"
	BucketUSR ErrorBucket = "USR"
)

type AppError struct {
	HTTPStatus int
	Identifier string // e.g. "0001"
	Bucket     ErrorBucket
	Message    string
}

func (e *AppError) Error() string {
	return e.Message
}

var (
	ErrUnauthorized = &AppError{
		HTTPStatus: 401,
		Bucket:     BucketUSR,
		Identifier: "0001",
		Message:    "unauthorized",
	}
	ErrForbidden = &AppError{
		HTTPStatus: 403,
		Bucket:     BucketUSR,
		Identifier: "0002",
		Message:    "forbidden",
	}
	ErrNotFound = &AppError{
		HTTPStatus: 404,
		Bucket:     BucketUSR,
		Identifier: "0003",
		Message:    "not found",
	}
)

type ServiceConfig struct {
	DomainCode  string
	ServiceCode string
}

type errorResponse struct {
	Status    int
	Title     string
	Detail    string
	Instance  string
	ErrorCode string
}

func lengthOfLastWord(s string) uint16 {
	runes := []rune(s)
	n := len(runes) - 1
	var l uint16

	for i := n; i >= 0; i-- {
		if runes[i] != ' ' {
			l += 1
		} else {
			if l > 0 {
				break
			}
		}
	}
	return l
}

func validWordSquare(words []string) bool {
	rows := len(words)
	var cols int
	if rows == 0 {
		return false
	}
	if rows > 0 {
		cols = len(words[0])
	}
	if rows != cols {
		return false
	}

	for i, word := range words {
		for j, r := range word {
			if j >= len(words) || i >= len(words[j]) ||
				r != rune(words[j][i]) {
				return false
			}
		}
	}
	return true
}

func confusingNumber(k int) bool {
	confusing := map[int]int{
		0: 0,
		1: 1,
		6: 9,
		8: 8,
		9: 6,
	}
	n := k
	var m int
	for ; n > 0; n = n / 10 {
		r := n % 10
		c, exists := confusing[r]
		if !exists {
			return false
		}
		m = (m * 10) + c
	}

	return k != m
}

func anagramMappings(nums1 []int, nums2 []int) []int {
	res := make([]int, len(nums1))
	for i, n1 := range nums1 {
		for j, n2 := range nums2 {
			if n1 == n2 {
				res[i] = j
				nums2[j] = -1
				break
			}
		}
	}
	return res
}

func makeSimilarPairsMap(similarPairs [][]string) map[string]string {
	similarPairsMap := make(map[string]string)
	for _, pair := range similarPairs {
		similarPairsMap[pair[0]] = pair[1]
	}

	return similarPairsMap
}

func areSentencesSimilar(sentence1 []string, sentence2 []string, similarPairs [][]string) bool {
	if len(sentence1) != len(sentence2) {
		return false
	}

	similarMap := makeSimilarPairsMap(similarPairs)

	for i := 0; i < len(sentence1); i++ {
		if sentence1[i] != sentence2[i] {
			// if the words aren't same, check if they are similar pairs

			if similarMap[sentence1[i]] != sentence2[i] && similarMap[sentence2[i]] != sentence1[i] {
				return false
			}
		}
	}

	return true
}

func countSeniors(details []string) int {
	var res int

	for _, perDeet := range details {
		age, _ := strconv.ParseInt(perDeet[11:13], 10, 64)
		if age > 60 {
			res++
		}
	}
	return res
}

func findMaxConsecutiveOnes(nums []int) int {
	var res, curr int

	for _, n := range nums {
		if n == 1 {
			curr++
		} else {
			res = max(res, curr)
			curr = 0
		}
	}
	// Edge case when nums has all 1
	res = max(res, curr)

	return res
}

func longestCommonPrefix(strs []string) string {
	commonPre := strs[0]

	for i := 1; i < len(strs); i++ {
		commonPre = getPrefix(commonPre, strs[i])
	}

	return commonPre
}

func getPrefix(a, b string) string {
	var p string
	l := min(len(a), len(b))

	if l == 0 {
		return ""
	}

	var i int
	for i = 0; i < l; i++ {
		if a[i] != b[i] {
			break
		}
	}
	p = a[:i]

	return p
}

// O(n^2)
func stringMatching(words []string) []string {
	res := make(map[string]struct{})

	for _, word := range words {
		for _, n := range words {
			if word == n {
				continue
			}
			if strings.Index(n, word) != -1 {
				if _, ok := res[word]; !ok {
					res[word] = struct{}{}
				}
			}
		}
	}

	substr := make([]string, 0, len(res))

	for s := range res {
		substr = append(substr, s)
	}

	return substr
}

func groupAnagrams(strs []string) [][]string {
	anagramsGroupings := make(map[[26]int][]string)
	for _, str := range strs {
		var ht [26]int
		for _, r := range str {
			ht[r-'a']++
		}
		anagramsGroupings[ht] = append(anagramsGroupings[ht], str)
	}

	var res [][]string
	for _, anagrams := range anagramsGroupings {
		res = append(res, anagrams)
	}
	return res
}

func removeElements(nums []int, val int) int {
	if len(nums) == 0 {
		return 0
	}

	// initially position k from end at non-val
	k := len(nums) - 1
	for nums[k] == val && k > 0 {
		k--
	}

	for i := 0; i < k; i++ {
		if nums[i] == val {
			// swap the vals at i and k
			nums[i], nums[k] = nums[k], nums[i]
			k--
			// again position k at next non-val
			for nums[k] == val && k > 0 {
				k--
			}
		}
	}

	if k == 0 && nums[k] == val {
		return k
	}
	return k + 1
}

func majorityElement(nums []int) int {
	winner := nums[0]
	count := 1

	for i := 1; i < len(nums); i++ {
		if nums[i] == winner {
			count++
		} else {
			count--
		}

		if count < 0 {
			winner = nums[i]
			count = 1
		}
	}
	return winner
}

func topKFrequent(nums []int, k int) []int {
	maxLen := 2000
	res := make([]int, 0, k)
	m := func(i int) int {
		return i + 1000
	}
	rev_m := func(i int) int {
		return i - 1000
	}
	sorted := bucketSort(nums, maxLen, m)
	ht := make(map[int][]int)
	for n, count := range sorted {
		ht[count] = append(ht[count], n)
	}
	countsArr := make([]int, len(nums)+1)

	for count, nums := range ht {
		countsArr[count] = len(nums)
	}

	for m := len(nums); m >= 0 && k > 0; m-- {
		if countsArr[m] > 0 {
			for _, n := range ht[m] {
				res = append(res, rev_m(n))
				k--
			}
		}
	}
	return res
}

func bucketSort(nums []int, len int, idxFn func(int) int) []int {
	bucket := make([]int, len)

	for _, n := range nums {
		bucket[idxFn(n)]++
	}

	return bucket
}

func sortArray(nums []int) []int {
	numToIdxMapper := func(num int) int {
		return num + 50000
	}
	bucketSorted := bucketSort(nums, 100001, numToIdxMapper)

	var res []int
	for idx, val := range bucketSorted {
		for val > 0 {
			res = append(res, idx-50000)
			val--
		}
	}
	return res
}

func sortColors(colors []int) []int {
	quickSort(colors, 0, len(colors)-1)
	return colors
}

func quickSort(nums []int, start int, end int) {
	// Base Case
	if end-start+1 <= 1 {
		return
	}

	pivot := nums[end]
	partitionIdx := start

	for i := start; i < end; i++ {
		if nums[i] < pivot {
			// swap value at i with sortIdx
			nums[partitionIdx], nums[i] = nums[i], nums[partitionIdx]
			partitionIdx++
		}
	}

	nums[end], nums[partitionIdx] = nums[partitionIdx], pivot

	// recursive call for left and right partitions
	quickSort(nums, start, partitionIdx-1)
	quickSort(nums, partitionIdx+1, end)
}

func isValidSudoku(board [][]byte) bool {
	type coord struct {
		r int
		c int
	}

	rowSet := make(map[int]map[byte]struct{})
	colSet := make(map[int]map[byte]struct{})
	subMatrixMap := make(map[coord]map[byte]struct{})

	for i := 0; i < 9; i++ {
		rowSet[i] = make(map[byte]struct{})
		colSet[i] = make(map[byte]struct{})

		if i%3 == 0 {
			for k := 0; k < 3; k++ {
				subMatrixMap[coord{i / 3, k}] = make(map[byte]struct{})
			}
		}
	}

	for r, row := range board {
		for c, n := range row {
			if n == '.' {
				continue
			}
			if _, found := rowSet[r][n]; found {
				return false
			}
			if _, found := colSet[c][n]; found {
				return false
			}

			subMatrixCoord := coord{r / 3, c / 3}
			if _, found := subMatrixMap[subMatrixCoord][n]; found {
				return false
			}

			rowSet[r][n] = struct{}{}
			colSet[c][n] = struct{}{}
			subMatrixMap[subMatrixCoord][n] = struct{}{}
		}
	}
	return true
}

func longestConsecutive(nums []int) int {
	if len(nums) == 0 {
		return 0
	}
	set := make(map[int]struct{})
	longest := 1

	for _, n := range nums {
		set[n] = struct{}{}
	}

	for _, n := range nums {
		// check if 'n' is in middle of a sequence
		if _, found := set[n-1]; found {
			continue
		}

		// at this point, 'n' is established to be start of sequence
		// check if subsequent n+1 exists
		k := n
		l := 1
		for {
			if _, exists := set[k+1]; exists {
				k = k + 1
				l++
			} else {
				break
			}
		}
		longest = max(l, longest)
	}
	return longest
}

func maxProfitII(prices []int) int {
	if len(prices) == 1 {
		return 0
	}

	profit := 0
	buyPrice := prices[0]
	prices = prices[1:]
	for _, price := range prices {
		if price < buyPrice {
			buyPrice = price
		} else {
			profit += price - buyPrice
			buyPrice = price
		}
	}
	return profit
}

func majorityElementII(nums []int) []int {
	majorityEls := make(map[int]int)
	partitionSize := len(nums) / 3

	for _, n := range nums {
		majorityEls[n] += 1

		if len(majorityEls) == 3 {
			for k, count := range majorityEls {
				if count == 1 {
					delete(majorityEls, k)
				}
				majorityEls[k] = count - 1
			}
		}
	}

	res := make([]int, 0)
	for k := range majorityEls {
		count := 0
		for _, n := range nums {
			if k == n {
				count++
			}
		}
		if count > partitionSize {
			res = append(res, k)
		}
	}
	return res
}

func firstMissingPositive(nums []int) int {
	hasOne := false

	size := len(nums)

	for i, n := range nums {
		if n == 1 {
			hasOne = true
		} else if n <= 0 || n > size {
			nums[i] = 1
		}
	}

	if !hasOne {
		return 1
	}

	for _, n := range nums {
		i := abs(n) - 1
		if nums[i] > 0 {
			nums[i] = -nums[i]
		}
	}

	for i, n := range nums {
		if n > 0 {
			return i + 1
		}
	}
	return size + 1
}

func abs(n int) int {
	if n >= 0 {
		return n
	}
	return -n
}

func reverseString(s []byte) {
	if len(s) == 1 {
		return
	}

	l := 0
	r := len(s) - 1

	for l < r {
		s[l], s[r] = s[r], s[l]
		l++
		r--
	}
}

func isPalindrome(s string) bool {
	s = strings.ReplaceAll(s, " ", "")
	s = strings.ToLower(s)
	s = sanitize(s)

	if len(s) == 0 || len(s) == 1 {
		return true
	}

	l := 0
	r := len(s) - 1

	for l < r {
		if s[l] != s[r] {
			return false
		}
		l++
		r--
	}
	return true
}

func isAlphaNumeric(c rune) bool {
	// Check if the byte value falls within the range of alphanumeric characters
	return (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')
}

func sanitize(s string) string {
	var newS []rune
	for _, c := range s {
		if isAlphaNumeric(c) {
			newS = append(newS, c)
		}
	}
	return string(newS)
}

type PalindromeChecker struct {
	deleted bool
}

func (p PalindromeChecker) validPalindrome(s string) bool {
	if len(s) == 0 || len(s) == 1 {
		return true
	}

	if s[0] == s[len(s)-1] {
		return p.validPalindrome(s[1 : len(s)-1])
	} else {
		if p.deleted {
			return false
		} else {
			p.deleted = true
		}
		return p.validPalindrome(s[1:]) || p.validPalindrome(s[:len(s)-1])
	}
}

func mergeAlternately(word1 string, word2 string) string {
	i := 0
	j := 0
	sb := strings.Builder{}

	for i < len(word1) && j < len(word2) {
		sb.WriteByte(word1[i])
		sb.WriteByte(word2[j])
		i++
		j++
	}

	for i < len(word1) {
		sb.WriteByte(word1[i])
		i++
	}

	for j < len(word2) {
		sb.WriteByte(word2[j])
		j++
	}

	return sb.String()
}

func merge(nums1 []int, m int, nums2 []int, n int) {
	tmp := make([]int, m)

	for i := range m {
		tmp[i] = nums1[i]
	}

	k := 0
	p := 0
	j := 0

	for k < m && p < n {
		if tmp[k] < nums2[p] {
			nums1[j] = tmp[k]
			k++
		} else {
			nums1[j] = nums2[p]
			p++
		}
		j++
	}

	for k < m {
		nums1[j] = tmp[k]
		j++
		k++
	}

	for p < n {
		nums1[j] = nums2[p]
		j++
		p++
	}
}

func removeDuplicates(nums []int) int {
	if len(nums) == 1 {
		return 1
	}

	uniqueIdx := 0
	i := 1

	for i < len(nums) {
		if nums[i] != nums[i-1] {
			uniqueIdx++
			nums[uniqueIdx] = nums[i]
		}
		i++
	}

	return uniqueIdx + 1
}

func twoSum(numbers []int, target int) []int {
	var res []int

	l, r := 0, len(numbers)-1

	for l < r {
		sum := numbers[l] + numbers[r]
		if sum == target {
			res = append(res, l+1, r+1)
			break
		} else if sum > target {
			r--
		} else {
			l++
		}
	}

	return res
}

func threeSum(nums []int) [][]int {
	var res [][]int
	sort.Ints(nums)
	s := len(nums)

	for i, a := range nums {

		if i > 0 && a == nums[i-1] {
			continue
		}

		target := -a
		l := i + 1
		r := s - 1

		for l < r {
			sum := nums[l] + nums[r]
			if sum == target {
				res = append(res, []int{a, nums[l], nums[r]})
				l++
				for nums[l] == nums[l-1] && l < r {
					l++
				}
			} else if sum > target {
				r--
			} else {
				l++
			}
		}
	}

	return res
}

func fourSum(nums []int, target int) [][]int {
	if len(nums) < 4 {
		return [][]int{}
	}

	var res [][]int

	sort.Ints(nums)
	s := len(nums)

	for i := 0; i < s-3; i++ {

		a := nums[i]

		if i > 0 && a == nums[i-1] {
			continue
		}

		for k := i + 1; k < len(nums)-2; k++ {
			b := nums[k]

			if k-i > 1 && b == nums[k-1] {
				continue
			}

			twoSumTarget := target - a - b
			l := k + 1
			r := s - 1

			for l < r {
				sum := nums[l] + nums[r]
				if sum == twoSumTarget {
					res = append(res, []int{a, b, nums[l], nums[r]})
					l++

					for nums[l] == nums[l-1] && l < r {
						l++
					}
				} else if sum > twoSumTarget {
					r--
				} else {
					l++
				}
			}

		}
	}
	return res
}

func maxWaterContainer(heights []int) int {
	if len(heights) == 2 {
		smallColumn := min(heights[0], heights[1])
		return smallColumn * smallColumn
	}

	var maxWater int
	l := 0
	r := len(heights) - 1

	for l < r {
		water := min(heights[l], heights[r]) * (r - l)
		maxWater = max(maxWater, water)
		if heights[l] < heights[r] {
			l++
		} else {
			r--
		}
	}
	return maxWater
}

func rotate(nums []int, k int) {
	if len(nums) == 1 {
		return
	}

	k = k % len(nums)

	// reverse the whole slice
	l := 0
	r := len(nums) - 1

	for l < r {
		nums[l], nums[r] = nums[r], nums[l]
		l++
		r--
	}

	// revers the first k elements
	l = 0
	r = k - 1
	for l < r {
		nums[l], nums[r] = nums[r], nums[l]
		l++
		r--
	}

	// reverse the remaining elements
	l = k
	r = len(nums) - 1
	for l < r {
		nums[l], nums[r] = nums[r], nums[l]
		l++
		r--
	}
}

func numRescueBoats(people []int, limit int) int {
	slices.Sort(people)

	var res int
	if len(people) == 1 {
		return 1
	}

	l := 0
	r := len(people) - 1

	for l <= r {
		if people[l]+people[r] <= limit {
			l++
		}
		res++
		r--
	}

	return res
}

func calPoints(ops []string) int {
	records := make([]int, 1000)
	i := -1

	for _, op := range ops {
		switch op {
		case "+":
			op1 := records[i]
			op2 := records[i-1]
			i++
			records[i] = op1 + op2
		case "D":
			i++
			prevScore := records[i-1]
			records[i] = 2 * prevScore
		case "C":
			records[i] = 30001
			i--
		default:
			score, _ := strconv.Atoi(op)
			i++
			records[i] = score
		}
	}

	var total int
	for k := 0; k <= i; k++ {
		if records[k] == 30001 {
			continue
		}
		total += records[k]
	}

	return total
}

type Stack[T any] struct {
	arr []T
	tos int
}

func NewStack[T any]() *Stack[T] {
	return &Stack[T]{
		arr: make([]T, 10000),
		tos: -1,
	}
}

func (s *Stack[T]) Push(val T) {
	s.tos++
	s.arr[s.tos] = val
}

func (s *Stack[T]) Pop() T {
	if s.tos < 0 {
		var a T
		return a
	}
	res := s.arr[s.tos]
	s.tos--
	return res
}

func (s *Stack[T]) Size() int {
	return len(s.arr)
}

func (s *Stack[T]) Peek() T {
	var p T
	if s.tos >= 0 {
		return s.arr[s.tos]
	}
	return p
}

func (s *Stack[T]) ToArray() []T {
	res := make([]T, 0, 100)
	for i := range s.tos + 1 {
		res = append(res, s.arr[i])
	}
	return res
}

func (s *Stack[T]) isEmpty() bool {
	return s.tos < 0
}

func asteroidCollision(asteroids []int) []int {
	stk := NewStack[int]()

	var asteroidDestroyed bool
	for _, asteroid := range asteroids {
		asteroidDestroyed = false
		if stk.isEmpty() || stk.Peek() < 0 || asteroid > 0 {
			stk.Push(asteroid)
		} else {
			// control will enter only when incoming asteroid is -ve
			for !stk.isEmpty() && stk.Peek() > 0 {
				o := stk.Pop()
				if o+asteroid < 0 {
					continue
				} else if o+asteroid == 0 {
					asteroidDestroyed = true
					break
				} else {
					asteroidDestroyed = true
					stk.Push(o)
					break
				}
			}

			if !asteroidDestroyed {
				stk.Push(asteroid)
			}
		}
	}

	return stk.ToArray()
}

func modInt(a int) int {
	if a < 0 {
		return -a
	}
	return a
}

func simplifyPath(path string) string {
	prevDir := ".."
	pathFrags := strings.Split(path, "/")

	stk := NewStack[string]()

	for _, frag := range pathFrags {
		if len(frag) == 0 || frag == "." {
			continue
		} else if frag == prevDir {
			stk.Pop()
		} else {
			stk.Push(frag)
		}
	}

	res := strings.Builder{}
	res.WriteString("/")
	fragArr := stk.ToArray()
	res.WriteString(strings.Join(fragArr, "/"))

	return res.String()
}

func decodeString(s string) string {
	if len(s) < 4 {
		return s
	}

	stk := NewStack[any]()

	var res strings.Builder

	var multiplier int
	for _, c := range s {

		digit, err := strconv.ParseInt(string(c), 10, 8)
		if err == nil {
			// rune is a digit
			multiplier = multiplier*10 + int(digit)
		} else if c == '[' {
			stk.Push(multiplier)
			multiplier = 0
		} else if c == ']' {
			var s string
			var n int

			for {
				o := stk.Pop()
				tmp, ok := o.(string)
				if ok {
					s = tmp + s
				} else {
					n, _ = o.(int)
					break
				}
			}

			r := strings.Repeat(s, n)

			if stk.isEmpty() {
				res.WriteString(r)
			} else {
				stk.Push(r)
			}
		} else if stk.isEmpty() {
			// rune is a letter but outside brackets
			res.WriteRune(c)
		} else {
			stk.Push(string(c))
		}
	}

	return res.String()
}

func dailyTemperatures(temperatures []int) []int {
	res := make([]int, len(temperatures))
	i := len(temperatures) - 1

	stk := NewStack[int]()

	stk.Push(i)
	res[i] = 0
	i--

	for ; i >= 0; i-- {
		currTemp := temperatures[i]

		for !stk.isEmpty() && currTemp >= temperatures[stk.Peek()] {
			_ = stk.Pop()
		}

		if stk.isEmpty() {
			res[i] = 0
		} else {
			res[i] = stk.Peek() - i
		}

		stk.Push(i)
	}

	return res
}

///////// Stock Spanner /////////////////////

type StockSpanner struct {
	stk *Stack[int]
}

func NewStockSpanner() StockSpanner {
	return StockSpanner{
		stk: NewStack[int](),
	}
}

func (this *StockSpanner) Next(price int) int {
	span := this.span(price)
	this.stk.Push(price)
	return span
}

func (this *StockSpanner) span(price int) int {
	res := 1

	arr := this.stk.ToArray()
	i := len(arr) - 1
	for i >= 0 && arr[i] <= price {
		res++
		i--
	}

	return res
}

/////////////////////////////////////////////////

type Pair struct {
	val int
	min int
}

type MinStack struct {
	arr []Pair
	tos int
}

func NewMinStack() MinStack {
	return MinStack{
		arr: make([]Pair, 1000),
		tos: -1,
	}
}

func (this *MinStack) Push(val int) {
	if this.tos == -1 {
		this.tos++
		this.arr[this.tos] = Pair{val: val, min: val}
		return
	}

	min := this.arr[this.tos].min
	if min > val {
		min = val
	}
	this.tos++
	this.arr[this.tos] = Pair{val, min}
}

func (this *MinStack) Pop() {
	this.tos--
}

func (this *MinStack) Top() int {
	return this.arr[this.tos].val
}

func (this *MinStack) GetMin() int {
	return this.arr[this.tos].min
}

func evalRPN(tokens []string) int {
	ops := map[string]struct{}{
		"+": {},
		"-": {},
		"*": {},
		"/": {},
	}
	stk := NewStack[string]()

	var res int
	for _, token := range tokens {
		if _, exists := ops[token]; exists {
			op2, _ := strconv.Atoi(stk.Pop())
			op1, _ := strconv.Atoi(stk.Pop())
			res = eval(token, op1, op2)
			stk.Push(strconv.Itoa(res))
		} else {
			stk.Push(token)
		}
	}
	res, _ = strconv.Atoi(stk.Pop())
	return res
}

func eval(operator string, op1, op2 int) int {
	switch operator {
	case "+":
		return op1 + op2
	case "-":
		return op1 - op2
	case "*":
		return op1 * op2
	default:
		return op1 / op2
	}
}

func carFleet(target int, position []int, speed []int) int {
	type Car struct {
		position int
		speed    int
	}

	carsArr := make([]Car, 0, len(position))

	for i, p := range position {
		carsArr = append(carsArr, Car{position: p, speed: speed[i]})
	}

	// slices.SortFunc(carsArr, func(a, b Car) int { return a.position - b.position })
	sort.SliceStable(carsArr, func(i, j int) bool { return carsArr[i].position < carsArr[j].position })

	stk := NewStack[float64]()

	for i := len(carsArr) - 1; i >= 0; i-- {
		car := carsArr[i]
		time := float64(target-car.position) / float64(car.speed)

		if stk.isEmpty() {
			stk.Push(time)
			continue
		}

		for !stk.isEmpty() && time > stk.Peek() {
			stk.Push(time)
		}
	}

	return stk.tos + 1
}

func largestRectangleArea(heights []int) int {
	var maxArea int

	type pair struct {
		idx    int
		height int
	}

	stk := NewStack[pair]()

	for i, h := range heights {
		if stk.isEmpty() {
			stk.Push(pair{i, h})
			continue
		}

		p := pair{-1, -1}
		for !stk.isEmpty() && stk.Peek().height >= h {
			// pop from Stack
			p = stk.Pop()

			// calculate area
			tmp := p.height * (i - p.idx)
			// compare with maxArea
			maxArea = max(maxArea, tmp)
		}
		// push current height with idx to which extends back
		if p.idx > -1 {
			stk.Push(pair{p.idx, h})
		} else {
			stk.Push(pair{i, h})
		}
	}

	// cal area remaining in stack
	s := len(heights)
	for !stk.isEmpty() {
		p := stk.Pop()
		tmp := p.height * (s - p.idx)
		maxArea = max(maxArea, tmp)
	}

	return maxArea
}

type FreqStack struct {
	arr          []int
	tos          int
	numFreqCount map[int]int
	maxCount     int
}

func NewFreqStack() FreqStack {
	return FreqStack{
		arr:          make([]int, 20000),
		tos:          -1,
		numFreqCount: make(map[int]int),
	}
}

func (this *FreqStack) Push(val int) {
	this.tos++
	this.arr[this.tos] = val
	this.numFreqCount[val]++
	this.maxCount = max(this.maxCount, this.numFreqCount[val])
}

func (this *FreqStack) Pop() int {
	k := []int{}
	for n, c := range this.numFreqCount {
		if c == this.maxCount {
			k = append(k, n)
		}
	}

	var i, res int
	if len(k) == 1 {

		// adjust the internal storage
		for i = this.tos; i >= 0; i-- {
			if this.arr[i] == k[0] {
				break
			}
		}
		for k := i + 1; k <= this.tos; k++ {
			this.arr[i] = this.arr[k]
			i++
		}

		this.tos--
		this.maxCount--
		res = k[0]
	} else {
	outer:
		for i = this.tos; i >= 0; i-- {
			for _, l := range k {
				if this.arr[i] == l {
					res = l
					break outer
				}
			}
		}

		for d := i + 1; d <= this.tos; d++ {
			this.arr[i] = this.arr[d]
			i++
		}

		this.tos--
	}
	this.numFreqCount[res]--

	return res
}

func binarySearch(nums []int, target int) int {
	if len(nums) == 1 && nums[0] == target {
		return 0
	}

	lo, hi := 0, len(nums)-1

	var mid int
	for lo <= hi {
		mid = lo + (hi-lo)/2

		if nums[mid] == target {
			return mid
		} else if nums[mid] > target {
			hi = mid - 1
		} else {
			lo = mid + 1
		}
	}

	return -1
}

func searchInsert(nums []int, target int) int {
	lo, hi := 0, len(nums)-1

	for lo <= hi {
		mid := lo + (hi-lo)/2

		if nums[mid] == target {
			return mid
		} else if nums[mid] < target {
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return lo
}

func mySqrt(x int) int {
	var res int

	lo, hi := 0, x

	for lo <= hi {
		mid := lo + (hi-lo)/2

		if mid*mid <= x {
			res = mid
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}

	return res
}

func getMax(arr []int) int {
	var maxEl int
	for _, n := range arr {
		maxEl = max(maxEl, n)
	}

	return maxEl
}

func shipWithinDays(weights []int, days int) int {
	lo := 0

	var hi int
	for _, wt := range weights {
		// maximum ship capacity is sum of all weigghts to carry all cargo together in one day
		hi += wt
		// creative way to set the lower bound of search range to max cargo weight
		// because, need minimum ship capacity to carry the heaviest cargo.
		if wt > lo {
			lo = wt
		}
	}

	minWt := hi
	for lo <= hi {
		cap := lo + (hi-lo)/2
		d := 1
		var cmltvWt int
		for _, wt := range weights {
			cmltvWt += wt
			if cmltvWt > cap {
				d++
				cmltvWt = wt
			}
		}

		if d <= days {
			minWt = cap
			hi = cap - 1
		} else {
			lo = cap + 1
		}
	}

	return minWt
}

func searchRange(nums []int, target int) []int {
	defaultRes := []int{-1, -1}

	if len(nums) == 0 {
		return defaultRes
	}

	lo, hi := 0, len(nums)-1

	for lo <= hi {
		mid := lo + (hi-lo)/2

		if nums[mid] == target {
			leftBound, rightBound := mid, mid
			// find left boundary
			for i := mid; i >= 0; i-- {
				if nums[i] == target {
					leftBound = i
				}
			}

			// find right bound
			for i := mid; i < len(nums); i++ {
				if nums[i] == target {
					rightBound = i
				}
			}

			return []int{leftBound, rightBound}
		} else if nums[mid] < target {
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return defaultRes
}

func findMin(nums []int) int {
	lo, hi := 0, len(nums)-1

	minN := 1001
	for lo <= hi {
		mid := lo + (hi-lo)/2

		if nums[mid] <= nums[hi] {
			minN = min(minN, nums[mid])
			hi = mid - 1
		} else {
			lo = mid + 1
		}
	}

	return minN
}

func searchInSortedArray(nums []int, target int) int {
	minIndx := findMinIdx(nums)

	if nums[minIndx] == target {
		return minIndx
	} else if nums[minIndx] < target && target <= nums[len(nums)-1] {
		res := binarySearch(nums[minIndx+1:], target)
		if res == -1 {
			return res
		}
		return minIndx + 1 + res
	} else {
		return binarySearch(nums[:minIndx], target)
	}
}

func findMinIdx(nums []int) int {
	lo, hi := 0, len(nums)-1

	minIndx := len(nums)
	for lo <= hi {
		mid := lo + (hi-lo)/2

		if nums[mid] <= nums[hi] {
			if minIndx == len(nums) || nums[mid] < nums[minIndx] {
				minIndx = mid
			}
			hi = mid - 1
		} else {
			lo = mid + 1
		}
	}
	return minIndx
}

func searchInRotatedSortedArrayII(nums []int, target int) bool {
	lo, hi := 0, len(nums)-1

	for lo <= hi {
		mid := lo + (hi-lo)/2

		if nums[mid] == target {
			return true
		}

		if nums[lo] < nums[mid] {
			if nums[lo] <= target && target < nums[mid] {
				hi = mid - 1
			} else {
				lo = mid + 1
			}
		} else if nums[lo] > nums[mid] {
			if nums[mid] < target && target <= nums[hi] {
				lo = mid + 1
			} else {
				hi = mid - 1
			}
		} else {
			lo += 1
		}
	}
	return false
}

func singleNonDuplicate(nums []int) int {
	// recursive flavour

	if len(nums) == 0 {
		return -1
	}

	if len(nums) == 1 {
		return nums[0]
	}

	lo, hi := 0, len(nums)-1
	mid := lo + (hi-lo)/2

	res := -1
	if mid > 0 && nums[mid-1] == nums[mid] {
		res = singleNonDuplicate(nums[:mid-1])
		if res == -1 {
			res = singleNonDuplicate(nums[mid+1:])
		}
	} else if mid < len(nums)-1 && nums[mid] == nums[mid+1] {
		res = singleNonDuplicate(nums[:mid])
		if res == -1 {
			res = singleNonDuplicate(nums[mid+2:])
		}
	} else {
		return nums[mid]
	}

	return res
}

func findKRotation(nums []int) int {
	lo, hi := 0, len(nums)-1

	var res int
	for lo <= hi {
		mid := lo + (hi-lo)/2

		if nums[mid] <= nums[hi] {
			res = mid
			hi = mid - 1
		} else {
			res = hi
			lo = mid + 1
		}
	}
	return res
}

func findKthPositive(arr []int, k int) int {
	lo, hi := 0, len(arr)-1

	var missing int
	for lo <= hi {
		mid := lo + (hi-lo)/2

		desiredN := mid + 1
		givenN := arr[mid]

		missing = givenN - desiredN

		if missing < k {
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}

	return lo + k
}

func missingElement(nums []int, k int) int {
	offset := nums[0]

	lo, hi := 0, len(nums)-1

	for lo <= hi {
		mid := lo + (hi-lo)/2

		desired := mid + offset
		given := nums[mid]

		if given-desired < k {
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}

	return offset + k + lo - 1
}

func minimumTime(time []int, totalTrips int) int64 {
	// calculate time taken by fastest bus to complete totalTrips
	minTime := slices.Min(time)

	lo, hi := 1, minTime*totalTrips

	var res int
	for lo <= hi {
		mid := lo + (hi-lo)/2

		var trips int
		for _, t := range time {
			trips += mid / t
		}

		if trips >= totalTrips {
			hi = mid - 1
			res = mid
		} else {
			lo = mid + 1
		}
	}
	return int64(res)
}

func minEatingSpeed(piles []int, h int) int {
	maxspeed := 1

	// find the minspeed i.e. lo and maxspeed i.e. hi
	for _, b := range piles {
		maxspeed = max(maxspeed, b)
	}

	lo, hi := 1, maxspeed

	var res int
	for lo <= hi {
		mid := lo + (hi-lo)/2

		var time int
		for _, b := range piles {
			if b%mid == 0 {
				time += b / mid
			} else {
				time += (b / mid) + 1
			}
		}

		if time <= h {
			hi = mid - 1
			res = mid
		} else {
			lo = mid + 1
		}

	}
	return res
}

func successfulPairs(spells []int, potions []int, success int64) []int {
	pairs := make([]int, len(spells))
	sort.Ints(potions)
	potionsLen := len(potions)

	for i, spell := range spells {

		lo, hi := 0, potionsLen-1

		res := -1
		for lo <= hi {
			mid := lo + (hi-lo)/2

			if int64(potions[mid]*spell) >= success {
				res = mid
				hi = mid - 1
			} else {
				lo = mid + 1
			}
		}
		if res == -1 {
			pairs[i] = 0
		} else {
			pairs[i] = potionsLen - res
		}
	}
	return pairs
}

func minimizeArrayValue(nums []int) int {
	lo := nums[0]
	hi := -1
	for _, n := range nums {
		if n > hi {
			hi = n
		}
	}

	if lo == hi {
		return lo
	}

	var res int
	for lo <= hi {
		minimalMax := lo + (hi-lo)/2

		if isValid(nums, minimalMax) {
			res = minimalMax
			hi = minimalMax - 1
		} else {
			lo = minimalMax + 1
		}
	}
	return res
}

func isValid(nums []int, sum int) bool {
	n := make([]int, len(nums))
	copy(n, nums)
	if n[0] > sum {
		return false
	}

	for i := len(n) - 1; i > 0; i-- {
		if n[i]-sum > 0 {
			diff := n[i] - sum
			n[i] = sum
			n[i-1] += diff
		}
	}

	return n[0] <= sum
}

func peakIndexInMountainArray(arr []int) int {
	lo, hi := 0, len(arr)-1

	var mid int
	for lo < hi {
		mid = lo + (hi-lo)/2

		if arr[mid] < arr[mid+1] {
			lo = mid + 1
		} else if arr[mid] > arr[mid+1] {
			hi = mid
		}
	}
	return lo
}

func minSpeedOnTime(dist []int, hour float64) int {
	res := -1
	n := len(dist)
	lo, hi := 1, 10000000

	for lo <= hi {
		mid := lo + (hi-lo)/2
		var time float64
		var i int
		for i = 0; i < n-1; i++ {
			time += math.Ceil(float64(dist[i]) / float64(mid))
		}
		time += float64(dist[i]) / float64(mid)

		if time <= hour {
			res = mid
			hi = mid - 1
		} else {
			lo = mid + 1
		}
	}

	return res
}

func arrangeCoins(n int) int {
	lo, hi := 1, math.MaxInt

	var res int

	for lo <= hi {
		mid := lo + (hi-lo)/2

		coinsNeeded := (mid * (mid + 1)) / 2

		if coinsNeeded <= n {
			res = mid
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return res
}

func minimizeMax(nums []int, p int) int {
	sort.Ints(nums)

	lo := 0
	hi := nums[len(nums)-1] - nums[0]

	var res int
	for lo <= hi {
		mid := lo + (hi-lo)/2

		if isMaxDiffPossible(nums, mid, p) {
			res = mid
			hi = mid - 1
		} else {
			lo = mid + 1
		}
	}
	return res
}

func isMaxDiffPossible(nums []int, maxDiff int, pairs int) bool {
	var i, c int
	for i < len(nums)-1 {
		if abs(nums[i]-nums[i+1]) <= maxDiff {
			c++
			i = i + 2

			if c >= pairs {
				return true
			}

		} else {
			i++
		}
	}

	return c >= pairs
}

func maximumBeauty(items [][]int, queries []int) []int {
	res := make([]int, len(queries))
	sort.Slice(items, func(i, j int) bool {
		return items[i][0] < items[j][0]
	})

	maxBeauty := items[0][1]
	for i := 1; i < len(items); i++ {
		maxBeauty = max(maxBeauty, items[i][1])
		items[i][1] = maxBeauty
	}

	for i, q := range queries {

		lo, hi := 0, len(items)-1
		for lo <= hi {
			mid := lo + (hi-lo)/2

			if items[mid][0] <= q {
				lo = mid + 1
			} else {
				hi = mid - 1
			}
		}
		if hi >= 0 && hi < len(items) {
			res[i] = items[hi][1]
		} else {
			res[i] = 0
		}
	}

	return res
}

func maximumCandies(candies []int, k int64) int {
	totalCandies := 0
	for _, c := range candies {
		totalCandies += c
	}
	lo, hi := 1, totalCandies/int(k)

	var res int
	for lo <= hi {
		var bags int
		mid := lo + (hi-lo)/2

		for _, candy := range candies {
			bags += candy / mid
		}

		if int64(bags) >= k {
			res = mid
			lo = mid + 1
		} else {
			hi = mid - 1
		}
	}
	return res
}

func minNumberOfSeconds(mountainHeight int, workerTimes []int) int64 {
	left := 1

	var slowest int
	for _, t := range workerTimes {
		slowest = max(slowest, t)
	}
	right := slowest * mountainHeight * (mountainHeight + 1) / 2

	res := int64(right)
	for left <= right {
		mid := left + (right-left)/2

		if canComplete(int64(mid), mountainHeight, workerTimes) {
			res = int64(mid)
			right = mid - 1
		} else {
			left = mid + 1
		}
	}

	return res
}

func canComplete(timeLimit int64, mountainHeight int, workerTimes []int) bool {
	totalReduction := int64(0)

	for _, t := range workerTimes {
		low, high := int64(0), int64(mountainHeight)

		for low <= high {
			mid := low + (high-low)/2
			timeRequired := int64(t) * (mid * (mid + 1)) / 2

			if timeRequired <= timeLimit {
				low = mid + 1
			} else {
				high = mid - 1
			}
		}

		totalReduction += high
		if totalReduction >= int64(mountainHeight) {
			return true
		}
	}
	return totalReduction >= int64(mountainHeight)
}

func avoidFlood(rains []int) []int {
	res := make([]int, len(rains))

	filledLake := make(map[int]int)
	dryDays := make([]int, 0)
	var dryDay int
	for i, l := range rains {
		if l == 0 {
			dryDays = append(dryDays, i)
			continue
		}

		res[i] = -1

		if d, exists := filledLake[l]; exists {
			dryDay, dryDays = nextDryDay(dryDays, d)
			if dryDay == -1 {
				return []int{}
			}
			res[dryDay] = l
		}
		filledLake[l] = i
	}

	for i, l := range res {
		if l == 0 {
			res[i] = 1
		}
	}

	return res
}

func nextDryDay(dryDays []int, filledDay int) (int, []int) {
	left, right := 0, len(dryDays)-1

	res := -1
	for left <= right {
		mid := left + (right-left)/2

		if dryDays[mid] > filledDay {
			res = mid
			right = mid - 1
		} else {
			left = mid + 1
		}
	}

	if res == -1 {
		return -1, dryDays
	}

	nextDryDay := dryDays[res]
	dryDays = append(dryDays[:res], dryDays[res+1:]...)

	return nextDryDay, dryDays
}

func repairCars(ranks []int, cars int) int64 {
	left := 1

	minRank := math.MaxInt
	for _, rank := range ranks {
		if rank < minRank {
			minRank = rank
		}
	}

	right := minRank * cars * cars

	var res int64
	for left <= right {
		mid := left + (right-left)/2

		if isPossible(ranks, cars, mid) {
			res = int64(mid)
			right = mid - 1
		} else {
			left = mid + 1
		}
	}

	return res
}

func isPossible(ranks []int, cars int, maxTime int) bool {
	for _, rank := range ranks {
		car := math.Floor(math.Sqrt(float64(maxTime) / float64(rank)))
		cars = cars - int(car)
	}
	return cars <= 0
}

func minimizedMaximum(n int, quantities []int) int {
	right := math.MinInt
	for _, a := range quantities {
		if a > right {
			right = a
		}
	}
	left := 1

	var res int

	for left <= right {
		mid := left + (right-left)/2

		stores := distribute(quantities, mid)
		if stores <= n {
			res = mid
			right = mid - 1
		} else {
			left = mid + 1
		}
	}

	return res
}

func distribute(quantities []int, limit int) int {
	var stores int

	for _, q := range quantities {
		stores += int(math.Ceil(float64(q) / float64(limit)))
	}

	return stores
}

func countFairPairs(nums []int, lower int, upper int) int64 {
	sort.Ints(nums)
	var res int

	for i, n := range nums {
		x := lowerBound(nums, i+1, len(nums)-1, lower-n)
		y := lowerBound(nums, i+1, len(nums)-1, upper+1-n)

		res += y - x
	}

	return int64(res)
}

func lowerBound(nums []int, left, right, target int) int {
	for left <= right {
		mid := left + (right-left)/2

		if nums[mid] >= target {
			right = mid - 1
		} else {
			left = mid + 1
		}
	}
	return left
}

func divisionOps(nums []int, factor int) int {
	var res int
	for _, b := range nums {
		if b > factor {
			op := b / factor
			if b%factor == 0 {
				op -= 1
			}
			res += op
		}
	}
	return res
}

func minimumSize(nums []int, maxOperations int) int {
	left := 1
	right := slices.Max(nums)

	var res int
	for left <= right {
		mid := left + (right-left)/2

		if divisionOps(nums, mid) <= maxOperations {
			res = mid
			right = mid - 1
		} else {
			left = mid + 1
		}
	}
	return res
}

type MountainArray interface {
	get(index int) int
	length() int
}

type mountainArray struct {
	arr []int
}

func (ma *mountainArray) get(index int) int {
	return ma.arr[index]
}

func (ma *mountainArray) length() int {
	return len(ma.arr)
}

func findInMountainArray(target int, mountainArr MountainArray) int {
	// find peak

	size := mountainArr.length()
	left, right := 0, size-1
	for left < right {
		mid := left + (right-left)/2

		if mountainArr.get(mid) > mountainArr.get(mid+1) {
			right = mid
		} else {
			left = mid + 1
		}
	}
	peak := left

	// binary search on strictly increasing arr
	left, right = 0, peak
	for left <= right {
		mid := left + (right-left)/2

		e := mountainArr.get(mid)

		if e == target {
			return mid
		} else if e < target {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}

	left, right = peak+1, size-1
	for left <= right {
		mid := left + (right-left)/2

		e := mountainArr.get(mid)

		if e == target {
			return mid
		} else if e < target {
			right = mid - 1
		} else {
			left = mid + 1
		}
	}

	return -1
}

func minDays(bloomDay []int, m int, k int) int {
	left, right := slices.Min(bloomDay), slices.Max(bloomDay)
	res := -1
	for left <= right {
		mid := left + (right-left)/2

		if bouquets(bloomDay, mid, k) >= m {
			res = mid
			right = mid - 1
		} else {
			left = mid + 1
		}
	}

	return res
}

func bouquets(bloomDay []int, day, k int) int {
	var bouquets int
	var x int
	for _, bd := range bloomDay {

		if bd <= day {
			x++
		} else {
			x = 0
		}

		if x == k {
			bouquets++
			x = 0
		}
	}

	return bouquets
}

func countPairs(nums []int, target int) int {
	slices.Sort(nums)

	arrSize := len(nums)
	var res int
	for i, a := range nums {
		b := target - a

		if b < a {
			break
		}

		lo, hi := i+1, arrSize-1

		for lo <= hi {
			mid := lo + (hi-lo)/2

			if nums[mid] < b {
				lo = mid + 1
			} else {
				hi = mid - 1
			}
		}

		res += lo - i - 1

	}
	return res
}

func possibleFreqWithKOps(nums []int, prefixArr []int, f int, k int64) bool {
	left, right := 0, f-1

	for right < len(nums) {
		mid := (left + right) / 2

		var got int
		if mid > 0 {
			got += prefixArr[mid-1]
		}
		if left > 0 {
			got = got - prefixArr[left-1]
		}
		ops := nums[mid]*(mid-left) - got
		got = prefixArr[right] - prefixArr[mid]

		ops += got - (nums[mid] * (right - mid))
		if int64(ops) <= k {
			return true
		} else {
			left++
			right++
		}
	}

	return false
}

func maxFrequencyScore(nums []int, k int64) int {
	slices.Sort(nums)

	prefixSum := make([]int, len(nums))
	for i, e := range nums {
		if i == 0 {
			prefixSum[i] = e
		} else {
			prefixSum[i] = prefixSum[i-1] + e
		}
	}

	l, r := 1, len(nums)
	var res int
	for l <= r {
		f := l + (r-l)/2

		if possibleFreqWithKOps(nums, prefixSum, f, k) {
			res = f
			l = f + 1
		} else {
			r = f - 1
		}
	}
	return res
}

func maxScore(points []int, m int) int64 {
	var l, r, res int64
	l, r = 1, 1e15

	for l <= r {
		mid := l + (r-l)/2

		if possibleInMMoves(points, mid, int64(m)) {
			res = mid
			l = mid + 1
		} else {
			r = mid - 1
		}
	}
	return res
}

func ceilDiv(a, b int64) int64 {
	return (a + b - 1) / b
}

func possibleInMMoves(points []int, targetScore int64, maxMoves int64) bool {
	var toPlay, advanceGamesNext, moves, normalMoves int64
	for i := 0; i < len(points); i++ {

		toPlay = ceilDiv(targetScore, int64(points[i]))

		if advanceGamesNext >= toPlay {
			normalMoves++
			advanceGamesNext = 0
		} else {
			alreadyScored := advanceGamesNext * int64(points[i])
			remainingGamesToPlay := ceilDiv(targetScore-alreadyScored, int64(points[i]))
			moves += (remainingGamesToPlay * 2) - 1
			moves += normalMoves
			normalMoves = 0
			advanceGamesNext = remainingGamesToPlay - 1

			if moves > maxMoves {
				return false
			}
		}
	}
	return moves <= maxMoves
}

func containsNearbyDuplicate(nums []int, k int) bool {
	i, j := 0, 0
	s := make(map[int]struct{})

	for j-i <= k && j < len(nums) {
		if _, exists := s[nums[j]]; exists {
			return true
		}
		s[nums[j]] = struct{}{}
		j++
	}

	for j < len(nums) {
		delete(s, nums[i])
		i++
		if _, exists := s[nums[j]]; exists {
			return true
		}
		s[nums[j]] = struct{}{}
		j++
	}
	return false
}

func apSum(a int, d int, n int) int {
	s := (n * (2*a + (n-1)*d)) / 2
	return s
}

func arrSum(index int, n int, value int) int {
	s := value

	leftSum := apSum(value-1, -1, min(index, value-1)) + max(0, index-value+1)

	rightSum := apSum(value-1, -1, min(n-1-index, value-1)) + max(0, n-index-value)

	s += leftSum + rightSum

	return s
}

func maxValue(n int, index int, maxSum int) int {
	left, right := 1, maxSum

	var res int
	for left <= right {
		mid := left + (right-left)/2

		sum := arrSum(index, n, mid)
		if sum <= maxSum {
			res = mid
			left = mid + 1
		} else {
			right = mid - 1
		}
	}
	return res
}

func maxProfit(prices []int) int {
	var profit int
	bought := math.MaxInt

	for _, p := range prices {
		bought = min(bought, p)
		profit = max(profit, p-bought)
	}

	return profit
}

func maxDistancePossible(position []int, minForceDiff int, balls int) bool {
	placed := 1
	lastPlacedAt := position[0]

	for i := 1; i < len(position); i++ {
		if position[i]-lastPlacedAt >= minForceDiff {
			placed++
			lastPlacedAt = position[i]
		}

		if placed == balls {
			break
		}
	}

	return placed == balls
}

func maxDistance(position []int, m int) int {
	sort.Ints(position)
	minPos := position[0]
	maxPos := position[len(position)-1]
	left, right := 1, maxPos-minPos
	var res int

	for left <= right {
		mid := left + (right-left)/2

		if maxDistancePossible(position, mid, m) {
			res = mid
			left = mid + 1
		} else {
			right = mid - 1
		}
	}
	return res
}

func lengthOfLongestSubstring(s string) int {
	cache := make(map[rune]struct{})
	var res, k int

	for i, r := range s {
		for {
			if _, exists := cache[r]; exists {
				delete(cache, rune(s[k]))
				k++
			} else {
				break
			}
		}
		cache[r] = struct{}{}
		res = max(res, i-k+1)
	}

	return res
}

func countPairsWithDiff(nums []int, diff int) int {
	i, j := 0, 1
	var count int

	for j < len(nums) {
		if nums[j]-nums[i] <= diff {
			count += j - i
			j++
		} else {
			i++
			if i == j {
				j++
			}
		}
	}
	return count
}

func smallestDistancePair(nums []int, k int) int {
	sort.Ints(nums)
	smallest := nums[0]
	largest := nums[len(nums)-1]

	var res int
	lo, hi := 0, (largest - smallest)

	for lo <= hi {
		diff := lo + (hi-lo)/2

		c := countPairsWithDiff(nums, diff)
		if c >= k {
			res = diff
			hi = diff - 1
		} else {
			lo = diff + 1
		}
	}

	return res
}

func maxProfitAssignment(difficulty []int, profit []int, worker []int) int {
	type job struct {
		difficulty int
		profit     int
	}

	jobs := make([]job, 0, len(difficulty))

	for i, d := range difficulty {
		jobs = append(jobs, job{d, profit[i]})
	}

	slices.SortFunc(jobs, func(a, b job) int {
		if a.difficulty < b.difficulty {
			return -1
		} else if a.difficulty > b.difficulty {
			return 1
		} else {
			return 0
		}
	})

	var maxProfitSeen int
	for i, j := range jobs {
		if j.profit > maxProfitSeen {
			maxProfitSeen = j.profit
		} else {
			j.profit = maxProfitSeen
			jobs[i] = j
		}
	}

	e := len(jobs) - 1
	var maxProfit int
	for _, w := range worker {
		lo, hi := 0, e

		var profit int
		for lo <= hi {
			mid := lo + (hi-lo)/2

			if jobs[mid].difficulty <= w {
				profit = jobs[mid].profit
				lo = mid + 1
			} else {
				hi = mid - 1
			}
		}
		maxProfit += profit
	}
	return maxProfit
}

func canBeSplit(nums []int, maxSum, m int) bool {
	var splits, sum int
	for _, n := range nums {
		if sum+n <= maxSum {
			sum += n
		} else {
			splits++
			sum = n
		}
	}

	return splits+1 <= m
}

func splitArray(nums []int, m int) int {
	lo := slices.Max(nums)
	var hi int
	for _, n := range nums {
		hi += n
	}

	var res int
	for lo <= hi {
		mid := lo + (hi-lo)/2

		if canBeSplit(nums, mid, m) {
			res = mid
			hi = mid - 1
		} else {
			lo = mid + 1
		}
	}
	return res
}

func findMedianSortedArrays(nums1 []int, nums2 []int) float64 {
	if len(nums2) < len(nums1) {
		nums1, nums2 = nums2, nums1
	}

	totalElements := len(nums1) + len(nums2)
	leftPart := (totalElements + 1) / 2

	lo, hi := 0, len(nums1)
	for lo <= hi {
		Px := lo + (hi-lo)/2 // from nums1 in left partition
		Py := leftPart - Px  // from nums2 in left partition

		// left partition
		var x1 int
		if Px == 0 {
			x1 = math.MinInt
		} else {
			x1 = nums1[Px-1]
		}

		var x2 int
		if Py == 0 {
			x2 = math.MinInt
		} else {
			x2 = nums2[Py-1]
		}

		// right partition
		var x3 int
		if Px == len(nums1) {
			x3 = math.MaxInt
		} else {
			x3 = nums1[Px]
		}

		var x4 int
		if Py == len(nums2) {
			x4 = math.MaxInt
		} else {
			x4 = nums2[Py]
		}

		if x1 <= x4 && x2 <= x3 { // we have created the correct partitions
			if totalElements%2 == 1 { // if odd, then 1 median
				return float64(max(x1, x2))
			} else {
				return float64((max(x1, x2) + min(x3, x4))) / 2
			}
		}

		if x1 > x4 {
			hi = Px - 1
		} else {
			lo = Px + 1
		}

	}

	return -1
}

func characterReplacement(s string, k int) int {
	var l, r, maxF, res int
	chTab := make(map[byte]int)

	for r < len(s) {
		chTab[s[r]]++
		maxF = max(maxF, chTab[s[r]])

		winLen := r - l + 1

		if winLen-maxF > k {
			chTab[s[l]]--
			l++
			winLen = r - l + 1
		}

		res = max(res, winLen)
		r++

	}

	return res
}
