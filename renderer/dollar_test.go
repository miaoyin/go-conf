package renderer

import (
    "context"
    "fmt"
    "testing"

    "github.com/stretchr/testify/assert"
)

func TestDollar_base(t *testing.T) {
    rd := NewDollarRenderer()
    testCases := []struct{
        Raw []byte
        Vars map[string]any
        ExpectedData []byte
        ExpectedErr  bool
        Desc   string
    }{
        {
            Raw: nil,
            Vars: nil,
            ExpectedErr: false,
            Desc:   "vars变量可以为nil",
        },
    }
    for _, testCase := range testCases {
        data, err := rd.Render(context.Background(), nil, nil)
        if testCase.ExpectedErr {
            assert.EqualError(t, err, testCase.Desc)
        }else{
            assert.NoError(t, err)
        }
        fmt.Println("data:", string(data))
    }
}