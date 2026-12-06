// Package tagcode runs intel/rsp-sw-toolkit-im-suite-tagcode v1.2.1, which decodes only SGTIN-96 and SGTIN-198.
package tagcode

import (
	"github.com/intel/rsp-sw-toolkit-im-suite-tagcode/epc"

	"github.com/ZhijieGears/tagdata/bench/adapt/answer"
)

func Prepare(c map[string]any) any { return answer.Value(c) }

func Run(in any) any {
	v, _ := in.(string)
	uri, err := epc.SGTINToPureURI(v)
	if err != nil {
		return answer.Invalid
	}
	return uri
}
