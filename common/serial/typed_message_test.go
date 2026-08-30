package serial_test

import (
	"testing"

	. "github.com/arsydoni4326-alt/xray-core/common/serial"
	"google.golang.org/protobuf/types/descriptorpb"
)

func TestGetInstance(t *testing.T) {
	p, err := GetInstance("")
	if p != nil {
		t.Error("expected nil instance, but got ", p)
	}
	if err == nil {
		t.Error("expect non-nil error, but got nil")
	}
}

func TestConvertingNilMessage(t *testing.T) {
	x := ToTypedMessage(nil)
	if x != nil {
		t.Error("expect nil, but actually not")
	}
}

func TestTypedMessageDescriptorGoPackage(t *testing.T) {
	options, ok := File_common_serial_typed_message_proto.Options().(*descriptorpb.FileOptions)
	if !ok {
		t.Fatal("typed message descriptor has unexpected options type")
	}

	const want = "github.com/arsydoni4326-alt/xray-core/common/serial"
	if got := options.GetGoPackage(); got != want {
		t.Errorf("typed message descriptor go_package = %q, want %q", got, want)
	}
}
