package runners

import (
	"bytes"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/a01sa01to/compro-test-server/common"
	"github.com/a01sa01to/compro-test-server/models"
	"github.com/labstack/echo/v4"
)

func Register(runner models.Runner) error {
	req := models.RunnerRegisterRequest{
		ListResponseItem: models.ListResponseItem{
			Language:     runner.Language(),
			CompilerName: runner.CompilerName(),
			Label:        runner.Label(),
		},
		Entrypoint: runner.Entrypoint(),
		Secret:     os.Getenv(common.RegisterTokenEnvKey),
	}

	b, _ := json.Marshal(req)
	body := bytes.NewReader(b)

	client := &http.Client{
		Timeout: 10 * time.Second,
	}
	resp, err := client.Post("http://server:8080/register", "application/json", body)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		return err
	}

	log.Printf("Registered: %s [%s]", runner.Language(), runner.CompilerName())
	return nil
}

func Start(runner models.Runner) {
	err := Register(runner)
	if err != nil {
		panic(err)
	}

	e := echo.New()

	e.GET("/ping", func(c echo.Context) error {
		return c.NoContent(http.StatusNoContent)
	})

	e.POST("/run", func(c echo.Context) error {
		// validation
		body := new(models.RunQueryRequest)
		if err := c.Bind(body); err != nil {
			return common.BadRequest(c)
		}

		result, err := runner.Run(models.RunnerParams{
			SourceCode: body.SourceCode,
			Stdin:      body.Stdin,
		})
		if err != nil {
			log.Fatalln(err)
			return common.InternalError(c)
		}

		return c.JSON(http.StatusOK, result)
	})

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	go func() {
		if err := e.Start(":80"); err != nil && err != http.ErrServerClosed {
			e.Logger.Fatal("shutting down the server")
		}
	}()

	<-ctx.Done()
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := e.Shutdown(ctx); err != nil {
		e.Logger.Fatal(err)
	}
}
