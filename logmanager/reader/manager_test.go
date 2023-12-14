package logs

import (
	"fmt"
	"github.com/gocarina/gocsv"
	"strings"
	"testing"
)

func TestFiles(t *testing.T) {

	s := `podName,filename,fin,lineNo,offset
train-8e46b90c-703a-4e47-b10c-030fb5b99761-qtmgl,app-2023-12-01T13-07-48.236.log,false,0,0
train-8e46b90c-703a-4e47-b10c-030fb5b99761-qtmgl,app-2023-12-01`

	var offsets Offsets
	if err := gocsv.Unmarshal(strings.NewReader(s), &offsets); err != nil {
		panic(err)
	}

	fmt.Println(s)
}
