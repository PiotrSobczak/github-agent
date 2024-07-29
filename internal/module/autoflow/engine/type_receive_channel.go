package engine

import (
	"fmt"

	starjson "go.starlark.net/lib/json"
	"go.starlark.net/starlark"
	"go.temporal.io/sdk/workflow"
)

const (
	signalChannelType = "signalChannel"
)

var (
	_ starlark.HasAttrs = (*receiveChannel)(nil)
)

type receiveChannel struct {
	ctx     workflow.Context
	members starlark.StringDict
	channel workflow.ReceiveChannel
}

func newReceiveChannel(ctx workflow.Context, channel workflow.ReceiveChannel) *receiveChannel {
	r := &receiveChannel{
		ctx:     ctx,
		members: map[string]starlark.Value{},
		channel: channel,
	}
	r.members["receive"] = starlark.NewBuiltin("receive", r.receive)
	return r
}

func (c *receiveChannel) receive(thread *starlark.Thread, fn *starlark.Builtin, args starlark.Tuple, kwargs []starlark.Tuple) (starlark.Value, error) {
	// TODO do we have a single type for all channels that contains a type of the value + the value? a-la protobuf.Any

	var res *SignalPayload // This only works for signal channels - good enough for the demo.
	more := c.channel.Receive(c.ctx, &res)

	payloadValue, err := starlark.Call(thread, starjson.Module.Members["decode"], starlark.Tuple{starlark.String(res.Payload)}, nil)
	if err != nil {
		return nil, err
	}

	return starlark.Tuple{payloadValue, starlark.Bool(more)}, nil
}

func (c *receiveChannel) Attr(name string) (starlark.Value, error) {
	return c.members[name], nil
}

func (c *receiveChannel) AttrNames() []string {
	return c.members.Keys()
}

func (c *receiveChannel) Freeze() {
	c.members.Freeze()
}

func (c *receiveChannel) Hash() (uint32, error) {
	return 0, fmt.Errorf("unhashable: %s", c.Type())
}

func (c *receiveChannel) String() string {
	return signalChannelType
}

func (c *receiveChannel) Truth() starlark.Bool {
	return true
}

func (c *receiveChannel) Type() string {
	return signalChannelType
}
