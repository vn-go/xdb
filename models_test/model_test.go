package modelstest

import (
	"testing"

	"github.com/vn-go/xdb"
)

func TestModel(t *testing.T) {

	for _, m := range xdb.ModelRegistry.GetAllModels() {
		t.Log(m)
	}

}
