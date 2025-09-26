package customvalidator

import (
	"errors"
	"fmt"
	"log/slog"

	"github.com/gofiber/fiber/v2"

	customresponse "github.com/cholazzzb/tform-be/pkg/custom-response"
)

type ok bool

func CheckUserID(ctx *fiber.Ctx, logger *slog.Logger) (string, ok, customresponse.ResponseFactory) {
	uID, success := ctx.Locals("user_id").(string)
	if !success {
		err := errors.New("failed to get userId from JWT")
		logger.Error(err.Error())
		return "", false, customresponse.Make(customresponse.EInternalServerError, ctx, nil)
	}

	if len(uID) == 0 {
		err := errors.New("len(userID) is 0 from JWT")
		logger.Error(err.Error())
		return "", false, customresponse.Make(customresponse.EBadRequest, ctx, err)
	}

	return uID, true, customresponse.Make(customresponse.Noop, ctx, nil)
}

func CheckPathParams(
	ctx *fiber.Ctx,
	pathParamsName string,
) (ok, string, customresponse.ResponseFactory) {
	params := ctx.Params(pathParamsName)
	if len(params) == 0 {
		return false, params, customresponse.Make(
			customresponse.EBadRequest,
			ctx,
			fmt.Sprintf("%s is missing from the request", pathParamsName),
		)
	}

	return true, params, customresponse.Make(customresponse.Noop, ctx, nil)
}

func CheckQueryParams(
	ctx *fiber.Ctx,
	queryParamStruct interface{},
) (ok, customresponse.ResponseFactory) {
	if err := ctx.QueryParser(queryParamStruct); err != nil {
		return false, customresponse.Make(
			customresponse.EBadRequest,
			ctx,
			"query params is in wrong format",
		)
	}

	return true, customresponse.Make(customresponse.Noop, ctx, nil)
}

func CheckSchema[T comparable](
	ctx *fiber.Ctx,
	reqSchema T,
) (ok, customresponse.ResponseFactory) {
	if errs := Validate(reqSchema); len(errs) > 0 {
		return false, customresponse.Make(customresponse.ERequestNotValid, ctx, errs)
	}

	return true, customresponse.Make(customresponse.Noop, ctx, nil)
}

func CheckReqBodySchema(
	ctx *fiber.Ctx,
	reqSchema interface{},
) (ok, customresponse.ResponseFactory) {
	if err := ctx.BodyParser(&reqSchema); err != nil {
		return false, customresponse.Make(customresponse.EBadRequest, ctx, "body request is in wrong format")
	}

	return CheckSchema(ctx, reqSchema)
}
