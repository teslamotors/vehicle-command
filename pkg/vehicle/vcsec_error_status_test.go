package vehicle

import (
	"testing"

	"google.golang.org/protobuf/proto"

	universal "github.com/teslamotors/vehicle-command/pkg/protocol/protobuf/universalmessage"
	"github.com/teslamotors/vehicle-command/pkg/protocol/protobuf/vcsec"
)

// A VCSEC command status that says ERROR with a signed message fault is the vehicle saying the
// command did not run. The fault is the only description of why, so it has to become an error.
func TestVCSECErrorStatusWithSignedFaultIsReported(t *testing.T) {
	payload, err := proto.Marshal(&vcsec.FromVCSECMessage{
		SubMessage: &vcsec.FromVCSECMessage_CommandStatus{
			CommandStatus: &vcsec.CommandStatus{
				OperationStatus: vcsec.OperationStatus_E_OPERATIONSTATUS_ERROR,
				SubMessage: &vcsec.CommandStatus_SignedMessageStatus{
					SignedMessageStatus: &vcsec.SignedMessageStatus{
						SignedMessageInformation: vcsec.SignedMessageInformation_E_SIGNEDMESSAGE_INFORMATION_FAULT_NOT_ON_WHITELIST,
					},
				},
			},
		},
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}

	message := &universal.RoutableMessage{
		Payload: &universal.RoutableMessage_ProtobufMessageAsBytes{ProtobufMessageAsBytes: payload},
	}
	fromVCSEC, err := unmarshalVCSECResponse(message)
	if err == nil {
		t.Fatalf("ERROR status with fault NOT_ON_WHITELIST returned no error (response %v)", fromVCSEC)
	}
	t.Logf("reported error: %v", err)
}

// The same status with no description at all is still a failure.
func TestVCSECErrorStatusWithoutDetailIsReported(t *testing.T) {
	payload, err := proto.Marshal(&vcsec.FromVCSECMessage{
		SubMessage: &vcsec.FromVCSECMessage_CommandStatus{
			CommandStatus: &vcsec.CommandStatus{
				OperationStatus: vcsec.OperationStatus_E_OPERATIONSTATUS_ERROR,
			},
		},
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	message := &universal.RoutableMessage{
		Payload: &universal.RoutableMessage_ProtobufMessageAsBytes{ProtobufMessageAsBytes: payload},
	}
	if _, err := unmarshalVCSECResponse(message); err == nil {
		t.Fatal("ERROR status with no detail returned no error")
	}
}
