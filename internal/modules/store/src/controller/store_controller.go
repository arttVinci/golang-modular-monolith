package controller

import (
	"github.com/arttVinci/golang-modular-monolith/internal/modules/store/src/model"
	"github.com/arttVinci/golang-modular-monolith/internal/modules/store/src/usecase"
	"github.com/arttVinci/golang-modular-monolith/internal/shared/middleware"
	"github.com/arttVinci/golang-modular-monolith/internal/shared/response"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

type StoreController struct {
	UseCase *usecase.StoreUseCase
	Log     *logrus.Logger
}

func NewStoreController(useCase *usecase.StoreUseCase, log *logrus.Logger) *StoreController {
	return &StoreController{UseCase: useCase, Log: log}
}

func (c *StoreController) Create(ctx *fiber.Ctx) error {
	user := middleware.GetUser(ctx)
	request := new(model.StoreRequest)
	if err := ctx.BodyParser(request); err != nil {
		c.Log.Warnf("Failed to parse request body : %+v", err)
		return fiber.ErrBadRequest
	}

	resp, err := c.UseCase.Create(ctx.UserContext(), user.ID, request)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusCreated).JSON(response.WebResponse[*model.StoreResponse]{
		Data:    resp,
		Message: "Store created successfully",
		Success: true,
	})
}

func (c *StoreController) GetMyStore(ctx *fiber.Ctx) error {
	user := middleware.GetUser(ctx)

	resp, err := c.UseCase.GetMyStore(ctx.UserContext(), user.ID)
	if err != nil {
		return err
	}

	return ctx.JSON(response.WebResponse[*model.StoreResponse]{
		Data:    resp,
		Message: "Store retrieved successfully",
		Success: true,
	})
}
