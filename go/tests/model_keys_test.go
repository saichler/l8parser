/*
© 2025 Sharon Aicler (saichler@gmail.com)

Layer 8 Ecosystem is licensed under the Apache License, Version 2.0.
You may obtain a copy of the License at:

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package tests

import (
	"fmt"
	"strings"
	"testing"

	parsing "github.com/saichler/l8parser/go/parser/service"
	"github.com/saichler/l8types/go/ifs"
	"github.com/saichler/l8types/go/testtypes"
	"github.com/saichler/l8types/go/types/l8reflect"
)

func parsingSLA(name string, item interface{}, keys ...string) *ifs.ServiceLevelAgreement {
	sla := ifs.NewServiceLevelAgreement(&parsing.ParsingService{}, name, 0, true, nil)
	sla.SetServiceItem(item)
	sla.SetPrimaryKeys(keys...)
	sla.SetArgs(false)
	return sla
}

// A parsing service whose item declares its key in the model needs no key
// in the SLA, and keys its items by the model's key.
func TestParsingServiceModelKey(t *testing.T) {
	vnic := topo.VnicByVnetNum(1, 2)
	vnic.Resources().Services().Activate(parsingSLA("ParseKey", &testtypes.TestDecorated{}), vnic)
	if _, ok := vnic.Resources().Services().ServiceHandler("ParseKey", 0); !ok {
		t.Fatal("the parsing service did not start")
	}
	node, ok := vnic.Resources().Introspector().NodeByTypeName("TestDecorated")
	if !ok {
		t.Fatal("no node for TestDecorated")
	}
	fields, err := vnic.Resources().Introspector().Decorators().Fields(node, l8reflect.L8DecoratorType_Primary)
	if err != nil || strings.Join(fields, ",") != "DecoratedId,Region" {
		t.Fatalf("expected the model's key DecoratedId,Region, got %v %v", fields, err)
	}
}

// With no key in the model or the SLA, the parsing service does not start.
func TestParsingServiceNoKey(t *testing.T) {
	vnic := topo.VnicByVnetNum(1, 2)
	defer func() {
		r := recover()
		if r == nil || !strings.Contains(fmt.Sprint(r), "no primary key for TestProtoSubSub") {
			t.Fatalf("expected the activation to fail with no primary key, got %v", r)
		}
	}()
	vnic.Resources().Services().Activate(parsingSLA("ParseNoKey", &testtypes.TestProtoSubSub{}), vnic)
}
