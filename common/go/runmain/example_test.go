package runmain

import (
	"context"
	"net/http"
	"time"
)

type exampleConf struct {
	DebugOptions
	ListenAddr string `envconfig:"listen_addr" default:":0"`
}

func (c *exampleConf) Validate() error {
	return c.DebugOptions.Validate()
}

func Example() {
	var cfg exampleConf

	NewAppBuilder("example_app", "example version").
		WithEnvConfig("example_app", &cfg).
		WithExitTimeout(5 * time.Second).
		Run(func(app Context) error {
			srv := &http.Server{
				Addr: cfg.ListenAddr,
			}

			checker := func() bool { return true }

			if err := app.SetLivenessCheck(checker); err != nil {
				return err
			}

			if err := app.SetReadinessCheck(checker); err != nil {
				return err
			}

			errCh := make(chan error)
			go func() {
				defer close(errCh)

				err := srv.ListenAndServe()
				if err != nil && err != http.ErrServerClosed {
					errCh <- err
				}
			}()

			ctx := app.Context()

			select {
			case err := <-errCh:
				panic(err)
			case <-ctx.Done():
				srv.Shutdown(context.Background())
			}

			return nil
		})
}
