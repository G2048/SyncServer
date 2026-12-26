package version

import (
	"fmt"
	"testing"
)

func TestVersion(t *testing.T) {
	buildInfo := NewVersionInfo()
	fmt.Println(fmt.Sprintf("%#v", buildInfo))
	payload, _ := buildInfo.ToJson()
	fmt.Println(fmt.Sprintf("%#v", string(payload)))
	buildInfo.Print()
}
