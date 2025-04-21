package util

import (
	"context"
	"encoding/json"
	"github.com/openai/openai-go"
	"github.com/openai/openai-go/packages/pagination"
	"github.com/openai/openai-go/responses"
	"strings"
	"sync"
)

func GenerateResponse(ctx context.Context, client *openai.Client, instruction, query, model, prvResponseId string) (resp string, respId string, err error) {
	param := responses.ResponseNewParams{
		Input:           responses.ResponseNewParamsInputUnion{OfString: openai.String(query)},
		Instructions:    openai.String(instruction),
		Model:           model,
		MaxOutputTokens: openai.Int(50000),
		// Reasoning: openai.ReasoningParam{
		// 	Effort: openai.ReasoningEffortMedium,
		// 	// GenerateSummary: openai.ReasoningGenerateSummaryConcise,
		// },
	}

	if prvResponseId != "" {
		param.PreviousResponseID = openai.String(prvResponseId)
	}

	res, err := client.Responses.New(ctx, param)
	if err != nil {
		return "", "", err
	}
	if res == nil {
		return "", "", nil
	}

	return res.OutputText(), res.ID, nil
}

// FormatVectorSearchResponse formats the response from a vector search
func FormatVectorSearchResponse(resp *pagination.Page[openai.VectorStoreSearchResponse]) (string, error) {
	if len(resp.Data) == 0 {
		return "", nil
	}

	var result string
	for _, data := range resp.Data {
		for _, content := range data.Content {
			result += content.Text + "\n"
		}
	}

	return result, nil
}

func JsonObj2KeyValueMap(obj []byte, into *map[string]openai.VectorStoreFileUpdateParamsAttributeUnion) error {
	var data map[string]string
	if err := json.Unmarshal(obj, &data); err != nil {
		return err
	}

	// Initialize the map if it's nil
	if *into == nil {
		*into = make(map[string]openai.VectorStoreFileUpdateParamsAttributeUnion)
	}

	// Convert the map to the desired type
	for key, value := range data {
		(*into)[key] = openai.VectorStoreFileUpdateParamsAttributeUnion{OfString: openai.String(value)}
	}

	return nil
}

var vietnameseMap = map[rune]rune{
	'à': 'a', 'á': 'a', 'ả': 'a', 'ã': 'a', 'ạ': 'a',
	'ă': 'a', 'ắ': 'a', 'ằ': 'a', 'ẳ': 'a', 'ẵ': 'a', 'ặ': 'a',
	'â': 'a', 'ấ': 'a', 'ầ': 'a', 'ẩ': 'a', 'ẫ': 'a', 'ậ': 'a',

	'À': 'A', 'Á': 'A', 'Ả': 'A', 'Ã': 'A', 'Ạ': 'A',
	'Ă': 'A', 'Ắ': 'A', 'Ằ': 'A', 'Ẳ': 'A', 'Ẵ': 'A', 'Ặ': 'A',
	'Â': 'A', 'Ấ': 'A', 'Ầ': 'A', 'Ẩ': 'A', 'Ẫ': 'A', 'Ậ': 'A',

	'đ': 'd', 'Đ': 'D',

	'è': 'e', 'é': 'e', 'ẻ': 'e', 'ẽ': 'e', 'ẹ': 'e',
	'ê': 'e', 'ế': 'e', 'ề': 'e', 'ể': 'e', 'ễ': 'e', 'ệ': 'e',
	'È': 'E', 'É': 'E', 'Ẻ': 'E', 'Ẽ': 'E', 'Ẹ': 'E',
	'Ê': 'E', 'Ế': 'E', 'Ề': 'E', 'Ể': 'E', 'Ễ': 'E', 'Ệ': 'E',

	'ì': 'i', 'í': 'i', 'ỉ': 'i', 'ĩ': 'i', 'ị': 'i',
	'Ì': 'I', 'Í': 'I', 'Ỉ': 'I', 'Ĩ': 'I', 'Ị': 'I',

	'ò': 'o', 'ó': 'o', 'ỏ': 'o', 'õ': 'o', 'ọ': 'o',
	'ô': 'o', 'ố': 'o', 'ồ': 'o', 'ổ': 'o', 'ỗ': 'o', 'ộ': 'o',
	'ơ': 'o', 'ớ': 'o', 'ờ': 'o', 'ở': 'o', 'ỡ': 'o', 'ợ': 'o',
	'Ò': 'O', 'Ó': 'O', 'Ỏ': 'O', 'Õ': 'O', 'Ọ': 'O',
	'Ô': 'O', 'Ố': 'O', 'Ồ': 'O', 'Ổ': 'O', 'Ỗ': 'O', 'Ộ': 'O',
	'Ơ': 'O', 'Ớ': 'O', 'Ờ': 'O', 'Ở': 'O', 'Ỡ': 'O', 'Ợ': 'O',

	'ù': 'u', 'ú': 'u', 'ủ': 'u', 'ũ': 'u', 'ụ': 'u',
	'ư': 'u', 'ứ': 'u', 'ừ': 'u', 'ử': 'u', 'ữ': 'u', 'ự': 'u',
	'Ù': 'U', 'Ú': 'U', 'Ủ': 'U', 'Ũ': 'U', 'Ụ': 'U',
	'Ư': 'U', 'Ứ': 'U', 'Ừ': 'U', 'Ử': 'U', 'Ữ': 'U', 'Ự': 'U',

	'ỳ': 'y', 'ý': 'y', 'ỷ': 'y', 'ỹ': 'y', 'ỵ': 'y',
	'Ỳ': 'Y', 'Ý': 'Y', 'Ỷ': 'Y', 'Ỹ': 'Y', 'Ỵ': 'Y',
}

func RemoveVietnameseAccents(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if mapped, ok := vietnameseMap[r]; ok {
			b.WriteRune(mapped)
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// Combine generates all combinations of r elements from the input slice.
// Optimized with goroutines at the top level.
func Combine[T comparable](input []T, r int) [][]T {
	n := len(input)
	if r > n || r <= 0 {
		return nil
	}

	var result [][]T
	var mu sync.Mutex
	var wg sync.WaitGroup

	// seqHelper performs the remaining selections sequentially.
	var seqHelper func(start, idx int, comb []T)
	seqHelper = func(start, idx int, comb []T) {
		if idx == r {
			tmp := make([]T, r)
			copy(tmp, comb)
			mu.Lock()
			result = append(result, tmp)
			mu.Unlock()
			return
		}
		limit := n - (r - idx) + 1
		for i := start; i < limit; i++ {
			comb[idx] = input[i]
			seqHelper(i+1, idx+1, comb)
		}
	}

	// At the top level, spawn a goroutine for each initial element.
	limit := n - r + 1
	for i := 0; i < limit; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			localComb := make([]T, r)
			localComb[0] = input[i]
			seqHelper(i+1, 1, localComb)
		}(i)
	}

	wg.Wait()
	return result
}

func Join(delimiter string, a ...string) string {
	var sb strings.Builder
	for i, str := range a {
		if i > 0 {
			sb.WriteString(delimiter)
		}
		sb.WriteString(str)
	}
	return sb.String()
}

// func BinarySearch[T ~[]E, E any, U comparable](arr T, target U, cmp func(a E, b U) int) int {
// 	low, high := 0, len(arr)-1
// 	for low <= high {
// 		mid := low + (high-low)/2
// 		compare := cmp(arr[mid], target)
// 		if compare == 0 {
// 			return mid
// 		}
// 		if compare < 0 {
// 			low = mid + 1
// 		} else {
// 			high = mid - 1
// 		}
// 	}
// 	return -1
// }

func ToString(a int) string {
	return string(rune(a))
}

func Match[T ~[][]E, E comparable](a T, b []E, opt any, cmpFn func(a, b []E, opt any) bool) bool {
	for _, item := range a {
		if cmpFn(item, b, opt) {
			return true
		}
	}
	return false
}

func Any[T comparable](a, b []T) bool {
	matchCount := 0
	for i := 0; i < len(a); i++ {
		for j := 0; j < len(b); j++ {
			if a[i] == b[j] {
				matchCount++
				break
			}
		}
	}

	return matchCount > 0
}

func All[T comparable](a, b []T) bool {
	if len(a) != len(b) {
		return false
	}

	for i := 0; i < len(a); i++ {
		found := false
		for j := 0; j < len(b); j++ {
			if a[i] == b[j] {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}

	return true
}
