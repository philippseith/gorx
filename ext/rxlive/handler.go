package rxlive

import (
	"context"
	_ "embed"
	"html/template"
	"log"
	"net/http"

	"github.com/jfyne/live"

	"github.com/philippseith/gorx/pkg/rx"
)

// NewHandler creates an http.Handler wrapping a live.Handler which fills the
// template with data of type T from the model parameter. Since live v0.16,
// socket/session identity is managed internally by live. sessionAuthKey is
// kept for API compatibility but ignored. To handle temporary connection losses
// on the client side, the
// live-hook-reload template can be included with {{ template live-hook-reload
// }} in your template.
func NewHandler[T any](tmpl *template.Template, model rx.Subscribable[T], sessionAuthKey []byte) http.Handler {
	_ = sessionAuthKey // live v0.16+ manages socket identity internally via ephemeral cookie IDs.

	var err error
	tmpl, err = tmpl.Parse(liveHookReload)
	if err != nil {
		log.Fatal(err)
	}

	h := live.NewHandler(live.WithTemplateRenderer(tmpl))

	h.MountHandler = func(ctx context.Context, socket *live.Socket) (any, error) {
		return newViewModel[T](ctx, socket, model)
	}

	h.UnmountHandler = func(socket *live.Socket) error {
		return tearDownViewModel[T](socket)
	}

	h.HandleSelf("vmChanged", func(_ context.Context, socket *live.Socket, d any) (any, error) {
		vm, okVM := socket.Assigns().(*viewModel[T])
		data, okData := d.(T)
		if okVM && okData {
			vm.SetData(data)
		}
		return vm, nil
	})

	return live.NewHttpHandler(context.Background(), h)
}

//go:embed reload.html
var liveHookReload string
