package message

import (
	"reflect"
	"testing"
)

func TestWriteLDAPMessage(t *testing.T) {

	var testData = getLDAPMessageTestData()
	for i, test := range testData {
		bytes, err := test.out.Write()
		if err != nil {
			t.Errorf("#%d error at offset %d (%s): %s\nEXPECTED BYTES: %#v\nWRITTEN BYTES: %#v\n", i, test.bytes.offset, test.bytes.DumpCurrentBytes(), err, test.bytes.getBytes(), bytes.getBytes())
		} else if !reflect.DeepEqual(bytes.getBytes(), test.bytes.getBytes()) {
			t.Errorf("#%d:\nGOT:\n%#+v\nEXPECTED:\n%#+v", i, bytes.getBytes(), test.bytes.getBytes())
		}
	}
}

func TestWriteINTEGERSignBit(t *testing.T) {
	for _, tc := range []struct {
		v    INTEGER
		want []byte
	}{
		{0, []byte{0x02, 0x01, 0x00}},
		{127, []byte{0x02, 0x01, 0x7f}},
		{128, []byte{0x02, 0x02, 0x00, 0x80}},
		{213, []byte{0x02, 0x02, 0x00, 0xd5}},
		{255, []byte{0x02, 0x02, 0x00, 0xff}},
		{256, []byte{0x02, 0x02, 0x01, 0x00}},
		{32768, []byte{0x02, 0x03, 0x00, 0x80, 0x00}},
		{2147483647, []byte{0x02, 0x04, 0x7f, 0xff, 0xff, 0xff}},
		{-1, []byte{0x02, 0x01, 0xff}},
		{-129, []byte{0x02, 0x02, 0xff, 0x7f}},
	} {
		b := NewBytes(tc.v.size(), make([]byte, tc.v.size()))
		n := tc.v.write(b)
		got := b.Bytes()
		if n != len(tc.want) || !reflect.DeepEqual(got, tc.want) {
			t.Errorf("INTEGER(%d): wrote % x (%d), want % x", tc.v, got, n, tc.want)
		}
		back, err := readINTEGER(NewBytes(0, got))
		if err != nil || back != tc.v {
			t.Errorf("INTEGER(%d): read back %d, err %v", tc.v, back, err)
		}
	}
}

// A BindResponse to message 213 must carry 213 back (02 02 00 D5). Writing it
// as 02 01 D5 makes it -43, so clients such as GeoSCADA drop the response and
// time out.
func TestWriteBindResponseHighMessageID(t *testing.T) {
	r := BindResponse{}
	r.SetResultCode(ResultCodeSuccess)
	m := NewLDAPMessageWithProtocolOp(r)
	m.SetMessageID(213)
	b, err := m.Write()
	if err != nil {
		t.Fatalf("Write: %v", err)
	}
	want := []byte{0x30, 0x0d, 0x02, 0x02, 0x00, 0xd5, 0x61, 0x07, 0x0a, 0x01, 0x00, 0x04, 0x00, 0x04, 0x00}
	if !reflect.DeepEqual(b.Bytes(), want) {
		t.Fatalf("wrote % x, want % x", b.Bytes(), want)
	}
	back, err := ReadLDAPMessage(NewBytes(0, b.Bytes()))
	if err != nil {
		t.Fatalf("read back: %v", err)
	}
	if back.MessageID() != 213 {
		t.Fatalf("read back message ID %d, want 213", back.MessageID())
	}
}
