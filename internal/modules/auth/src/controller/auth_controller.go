package controller

import (
	"github.com/arttVinci/golang-modular-monolith/internal/modules/auth/src/model"
	"github.com/arttVinci/golang-modular-monolith/internal/modules/auth/src/usecase"
	"github.com/arttVinci/golang-modular-monolith/internal/shared/middleware"
	"github.com/arttVinci/golang-modular-monolith/internal/shared/response"
	"github.com/gofiber/fiber/v2"
	"github.com/sirupsen/logrus"
)

type AuthController struct {
	UseCase *usecase.AuthUseCase
	Log     *logrus.Logger
}

func NewAuthController(useCase *usecase.AuthUseCase, log *logrus.Logger) *AuthController {
	return &AuthController{UseCase: useCase, Log: log}
}

func (c *AuthController) Register(ctx *fiber.Ctx) error {
	request := new(model.RegisterRequest)
	if err := ctx.BodyParser(request); err != nil {
		c.Log.Warnf("Failed to parse request body : %+v", err)
		return fiber.ErrBadRequest
	}

	resp, err := c.UseCase.Register(ctx.UserContext(), request)
	if err != nil {
		return err
	}

	return ctx.Status(fiber.StatusCreated).JSON(response.WebResponse[*model.UserResponse]{
		Data:    resp,
		Message: "User registered successfully",
		Success: true,
	})
}

func (c *AuthController) Login(ctx *fiber.Ctx) error {
	request := new(model.LoginRequest)
	if err := ctx.BodyParser(request); err != nil {
		c.Log.Warnf("Failed to parse request body : %+v", err)
		return fiber.ErrBadRequest
	}

	resp, err := c.UseCase.Login(ctx.UserContext(), request)
	if err != nil {
		return err
	}

	return ctx.JSON(response.WebResponse[*model.AuthResponse]{
		Data:    resp,
		Message: "Login successful",
		Success: true,
	})
}

func (c *AuthController) Current(ctx *fiber.Ctx) error {
	user := middleware.GetUser(ctx)

	resp, err := c.UseCase.Current(ctx.UserContext(), user.ID)
	if err != nil {
		return err
	}

	return ctx.JSON(response.WebResponse[*model.UserResponse]{
		Data:    resp,
		Message: "Current user retrieved",
		Success: true,
	})
}

func (c *AuthController) Logout(ctx *fiber.Ctx) error {
	user := middleware.GetUser(ctx)

	err := c.UseCase.Logout(ctx.UserContext(), user.JTI, user.Exp)
	if err != nil {
		return err
	}

	return ctx.JSON(response.WebResponse[any]{
		Data:    nil,
		Message: "Logout successful",
		Success: true,
	})
}
