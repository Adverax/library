package web

import (
	"errors"
	"net/http"

	"github.com/adverax/library/policy"
)

type MessengerBuilder struct {
	messenger *BaseMessenger
}

func NewMessengerBuilder() *MessengerBuilder {
	return &MessengerBuilder{
		messenger: &BaseMessenger{
			client: http.DefaultClient,
			policy: policy.DefaultPolicy,
			codec:  CodecDefault,
		},
	}
}

func (that *MessengerBuilder) WithClient(client HttpClient) *MessengerBuilder {
	that.messenger.client = client
	return that
}

func (that *MessengerBuilder) WithPolicy(policy policy.Policy) *MessengerBuilder {
	that.messenger.policy = policy
	return that
}

func (that *MessengerBuilder) WithCodec(codec Codec) *MessengerBuilder {
	that.messenger.codec = codec
	return that
}

func (that *MessengerBuilder) Build() (*BaseMessenger, error) {
	if err := that.checkRequiredFields(); err != nil {
		return nil, err
	}

	return that.messenger, nil
}

func (that *MessengerBuilder) checkRequiredFields() error {
	if that.messenger.client == nil {
		return ErrRequiredFieldClient
	}

	if that.messenger.policy == nil {
		return ErrRequiredFieldPolicy
	}

	if that.messenger.codec == nil {
		return ErrRequiredFieldCodec
	}

	return nil
}

var (
	ErrRequiredFieldClient = errors.New("required field 'client' is not set")
	ErrRequiredFieldPolicy = errors.New("required field 'policy' is not set")
	ErrRequiredFieldCodec  = errors.New("required field 'codec' is not set")
)
