package auth

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	authcontext "github.com/Adeyod/medicare-backend/internal/auth-context"
	"github.com/Adeyod/medicare-backend/internal/modules/auth/dto"
	"github.com/Adeyod/medicare-backend/internal/modules/auth/responses"
	"github.com/Adeyod/medicare-backend/internal/modules/blacklist"
	"github.com/Adeyod/medicare-backend/internal/modules/mail"
	refreshtoken "github.com/Adeyod/medicare-backend/internal/modules/refresh-token"
	"github.com/Adeyod/medicare-backend/internal/modules/token"
	tokeninterfaces "github.com/Adeyod/medicare-backend/internal/modules/token/interfaces"
	tokenschema "github.com/Adeyod/medicare-backend/internal/modules/token/schema"
	"github.com/Adeyod/medicare-backend/internal/modules/users"
	userdto "github.com/Adeyod/medicare-backend/internal/modules/users/dto"
	"github.com/Adeyod/medicare-backend/pkg/bcrypt"
	apperrors "github.com/Adeyod/medicare-backend/pkg/errors"
	jwt "github.com/Adeyod/medicare-backend/pkg/jwt"
	"go.mongodb.org/mongo-driver/v2/mongo"
)

type AuthService struct {
	usersService        *users.UsersService
	mailService         *mail.MailService
	tokenService        *token.TokenService
	jwtService          *jwt.JwtService
	refreshTokenService *refreshtoken.RefreshTokenService
	blacklistService    *blacklist.BlacklistService
}

func NewAuthService(
	usersService *users.UsersService,
	mailService *mail.MailService,
	jwtService *jwt.JwtService,
	tokenService *token.TokenService,
	refreshTokenService *refreshtoken.RefreshTokenService,
	blacklistService *blacklist.BlacklistService,

) *AuthService {
	return &AuthService{
		usersService:        usersService,
		jwtService:          jwtService,
		tokenService:        tokenService,
		mailService:         mailService,
		refreshTokenService: refreshTokenService,
		blacklistService:    blacklistService,
	}
}

func (service *AuthService) ResendEmailVerification(
	ctx context.Context,
	payload dto.ForgotPasswordDto,
) (string, error) {
	email := strings.ToLower(
		strings.TrimSpace(payload.Email),
	)

	user, err := service.usersService.FindByEmail(ctx, email)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) || apperrors.IsNotFound(err) {
			return "If this email address belongs to an account that requires verification, a verification token will be sent.", nil
		}

		return "", err
	}

	if user == nil {
		return "If this email address belongs to an account that requires verification, a verification token will be sent.", nil
	}

	if user.IsVerified {
		return "This email address has already being verified.", nil
	}

	purpose := tokenschema.TokenPurposeEmailVerification

	existingToken, err := service.tokenService.FindTokenByUserIDAndPurpose(
		ctx,
		user.ID,
		purpose,
	)

	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) && !apperrors.IsNotFound(err) {
		return "", err
	}

	var verificationToken *tokenschema.Token

	if err == nil && existingToken != nil {
		if time.Now().UTC().Before(existingToken.ExpiresAt) {
			verificationToken = existingToken
		} else {
			err = service.tokenService.DeleteToken(ctx, existingToken.Token)

			if err != nil {
				return "", err
			}
		}
	}

	if verificationToken == nil {
		verificationToken, err = service.tokenService.CreateToken(
			ctx,
			tokeninterfaces.TokenCreation{
				UserID:  user.ID,
				Purpose: purpose,
			},
		)

		if err != nil {
			return "", err
		}
	}

	err = service.mailService.SendVerificationEmail(
		ctx,
		user.Email,
		user.FirstName,
		verificationToken.Token,
	)

	if err != nil {
		return "", err
	}

	return "If this email address belongs to an account that requires verification, a verification token will be sent.", nil
}

func (service *AuthService) Register(
	ctx context.Context,
	payload dto.CreateUserDto,
) (string, error) {
	email := strings.ToLower(
		strings.TrimSpace(payload.Email),
	)

	existingUser, err := service.usersService.FindByEmail(ctx, email)

	if err == nil && existingUser != nil {
		return "", apperrors.Conflict("Email already exist")
	}

	if err != nil && !errors.Is(err, mongo.ErrNoDocuments) {
		return "", err
	}

	user, err := service.usersService.CreateUser(ctx, userdto.CreateUserDto{
		FirstName: payload.FirstName,
		LastName:  payload.LastName,
		Email:     payload.Email,
		Password:  payload.Password,
		Phone:     payload.Phone,
	})

	if err != nil {
		return "", err
	}

	input := tokeninterfaces.TokenCreation{
		UserID:  user.ID,
		Purpose: tokenschema.TokenPurposeEmailVerification,
	}

	verificationToken, err := service.tokenService.CreateToken(
		ctx,
		input,
	)

	if err != nil {
		return "", err
	}

	err = service.mailService.SendVerificationEmail(
		ctx,
		user.Email,
		user.FirstName,
		verificationToken.Token,
	)

	message := fmt.Sprintf(
		"%s %s, Your registration is successful, kindly check your email to proceed.",
		user.FirstName,
		user.LastName,
	)

	return message, err
}

func (service *AuthService) VerifyEmail(
	ctx context.Context,
	token string,
) (string, error) {
	tokenDocument, err := service.tokenService.FindToken(
		ctx,
		token,
		tokenschema.TokenPurposeEmailVerification,
	)

	if err != nil {
		return "", err
	}

	user, err := service.usersService.FindByID(ctx, tokenDocument.UserID)

	if err != nil {
		return "", err
	}

	if !time.Now().UTC().Before(tokenDocument.ExpiresAt) {
		err := service.tokenService.DeleteToken(
			ctx,
			tokenDocument.Token,
		)

		if err != nil {
			return "", err
		}

		newToken, err := service.tokenService.CreateToken(
			ctx,
			tokeninterfaces.TokenCreation{
				UserID:  user.ID,
				Purpose: tokenschema.TokenPurposeEmailVerification,
			},
		)

		if err != nil {
			return "", err
		}

		err = service.mailService.SendVerificationEmail(
			ctx,
			user.Email,
			user.FirstName,
			newToken.Token,
		)

		if err != nil {
			return "", err
		}

		return "", apperrors.BadRequest(
			"Verificatio token has expired. A new verification token has been sent to your email address.",
		)
	}

	if user.IsVerified {
		err := service.tokenService.DeleteToken(
			ctx,
			tokenDocument.Token,
		)

		if err != nil {
			return "", err
		}

		return "Email is already verified", nil
	}

	_, err = service.usersService.VerifyUser(
		ctx,
		user.ID,
	)

	if err != nil {
		return "", err
	}

	err = service.tokenService.DeleteToken(ctx, tokenDocument.Token)

	if err != nil {
		return "", err
	}

	return "Email verified successfully. You can login to your account.", nil
}

func (service *AuthService) Login(
	ctx context.Context,
	payload dto.LoginUserDto,
) (*responses.LoginResponse, error) {
	email := strings.ToLower(
		strings.TrimSpace(payload.Email),
	)

	user, err := service.usersService.FindByEmail(ctx, email)

	if err != nil {
		if errors.Is(err, mongo.ErrNoDocuments) {
			return nil, apperrors.Unauthorized("Invalid credentials.")
		}
		return nil, err
	}

	if user == nil {
		return nil, apperrors.Unauthorized("Invalid credentials.")
	}

	passwordMatch, err := bcrypt.ComparePassword(
		user.Password,
		payload.Password,
	)

	if err != nil {
		return nil, apperrors.Forbidden("Invalid credentials.")
	}

	if !passwordMatch {
		return nil, apperrors.Unauthorized(
			"Invalid credentials.",
		)
	}

	if !user.IsActive {
		return nil, apperrors.Forbidden(
			"Your account is inactive. Please contact support.",
		)
	}

	if !user.IsVerified {

		input := tokeninterfaces.TokenCreation{
			UserID:  user.ID,
			Purpose: tokenschema.TokenPurposeEmailVerification,
		}

		// FIRST: check whether a verification token already exists.
		existingToken, err :=
			service.tokenService.FindTokenByUserIDAndPurpose(
				ctx,
				user.ID,
				input.Purpose,
			)

		if err != nil {
			if !apperrors.IsNotFound(err) &&
				!errors.Is(err, mongo.ErrNoDocuments) {
				return nil, err
			}
			// Token does not exist:
			// NOW we create one.

			verificationToken, err :=
				service.tokenService.CreateToken(
					ctx,
					input,
				)

			if err != nil {
				return nil, err
			}

			err = service.mailService.SendVerificationEmail(
				ctx,
				user.Email,
				user.FirstName,
				verificationToken.Token,
			)

			if err != nil {
				return nil, err
			}

			return nil, apperrors.Unauthorized(
				"Please verify your email to proceed. A verification token has been sent to your email.",
			)
		}

		// A token already exists.
		// NOW check whether it has expired.

		if !time.Now().UTC().Before(existingToken.ExpiresAt) {

			// Existing token is expired.
			err = service.tokenService.DeleteToken(
				ctx,
				existingToken.Token,
			)

			if err != nil {
				return nil, err
			}

			newToken, err :=
				service.tokenService.CreateToken(
					ctx,
					input,
				)

			if err != nil {
				return nil, err
			}

			err = service.mailService.SendVerificationEmail(
				ctx,
				user.Email,
				user.FirstName,
				newToken.Token,
			)

			if err != nil {
				return nil, err
			}

			return nil, apperrors.Unauthorized(
				"Your verification token has expired. A new verification token has been sent to your email.",
			)
		}

		// Existing token is still valid.
		// Do NOT create another token.
		err = service.mailService.SendVerificationEmail(
			ctx,
			user.Email,
			user.FirstName,
			existingToken.Token,
		)

		if err != nil {
			return nil, err
		}

		return nil, apperrors.Unauthorized(
			"Please verify your email to proceed. Your verification token has been sent to your email.",
		)
	}

	refreshToken, err := service.refreshTokenService.GenerateRefreshToken(
		ctx,
		user.Email,
		user.Role,
		user.ID,
	)

	if err != nil {
		return nil, err
	}

	input := &authcontext.CurrentUser{
		Sub:   user.ID,
		Email: user.Email,
		Role:  string(user.Role),
	}

	accessToken, err := service.generateAccessToken(
		input,
	)

	if err != nil {
		return nil, err
	}

	resObj := &responses.LoginResponse{
		User:         user,
		AccessToken:  accessToken,
		RefreshToken: refreshToken,
	}

	return resObj, nil

}

func (service *AuthService) generateAccessToken(
	user *authcontext.CurrentUser,
) (string, error) {
	payload := map[string]any{
		"sub":   user.Sub.Hex(),
		"email": user.Email,
		"role":  user.Role,
	}

	return service.jwtService.Sign(
		payload,
		3*24*time.Hour,
	)

}

func (service *AuthService) ForgotPassword(
	ctx context.Context,
	payload dto.ForgotPasswordDto,
) (string, error) {
	email := strings.ToLower(
		strings.TrimSpace(payload.Email),
	)

	user, err := service.usersService.FindByEmail(ctx, email)

	if err != nil {
		return "", apperrors.NotFound("User not found.")
	}

	if user == nil {
		return "", apperrors.NotFound("User not found.")
	}

	purpose := tokenschema.TokenPurposePasswordReset

	existingToken, err := service.tokenService.FindTokenByUserIDAndPurpose(
		ctx,
		user.ID,
		purpose,
	)

	if err != nil && !apperrors.IsNotFound(err) {
		return "", err
	}

	var realToken string

	if err == nil && existingToken != nil {
		if time.Now().UTC().Before(existingToken.ExpiresAt) {

			realToken = existingToken.Token
		} else {
			err = service.tokenService.DeleteToken(
				ctx,
				existingToken.Token,
			)

			if err != nil {
				return "", err
			}

			newToken, err := service.tokenService.CreateToken(
				ctx,
				tokeninterfaces.TokenCreation{
					UserID:  user.ID,
					Purpose: purpose,
				},
			)

			if err != nil {
				return "", err
			}

			realToken = newToken.Token
		}
	} else {
		newToken, err := service.tokenService.CreateToken(
			ctx,
			tokeninterfaces.TokenCreation{
				UserID:  user.ID,
				Purpose: purpose,
			},
		)

		if err != nil {
			return "", err
		}

		realToken = newToken.Token
	}

	err = service.mailService.SendPasswordReset(
		ctx,
		user.Email,
		user.FirstName,
		realToken,
	)

	if err != nil {
		return "", err
	}

	message := fmt.Sprintf("%s, Please check your email for your password reset token.", user.FirstName)

	return message, nil
}

func (service *AuthService) ResetPassword(
	ctx context.Context,
	payload dto.ResetPasswordDto,
) (string, error) {

	purpose := tokenschema.TokenPurposePasswordReset

	findToken, err := service.tokenService.FindToken(
		ctx,
		payload.Token,
		purpose,
	)

	if err != nil {
		return "", apperrors.NotFound(
			"Token not found or token has expired.",
		)
	}

	if !time.Now().UTC().Before(findToken.ExpiresAt) {
		err = service.tokenService.DeleteToken(
			ctx,
			findToken.Token,
		)

		if err != nil {
			return "", err
		}

		return "", apperrors.NotFound(
			"Token not found or token has expired.",
		)
	}

	hashedPassword, err := bcrypt.HashPassword(payload.Password)

	if err != nil {
		return "", err
	}

	user, err := service.usersService.FindByID(
		ctx,
		findToken.UserID,
	)

	if err != nil {
		return "", err
	}

	if user == nil {
		return "", apperrors.NotFound(
			"User not found.",
		)
	}

	userRes, err := service.usersService.ChangePassword(
		ctx,
		user.ID,
		hashedPassword,
	)

	if err != nil {
		return "", err
	}

	err = service.tokenService.DeleteToken(
		ctx,
		findToken.Token,
	)

	if err != nil {
		return "", err
	}

	message := fmt.Sprintf(
		"%s, Your password has been successfully changed. You can now login with the new password.", userRes.FirstName,
	)

	return message, nil

}

func (service *AuthService) RequestAccessToken(
	ctx context.Context,
	user *authcontext.CurrentUser,
) (string, error) {
	if user == nil || user.Sub.IsZero() {
		return "", apperrors.Unauthorized("Invalid user information")
	}

	currentUser, err := service.usersService.FindByID(ctx, user.Sub)

	if err != nil {
		return "", err
	}

	if !currentUser.IsActive {
		return "", apperrors.Forbidden(
			"Your account is inactive. Please contact support.",
		)
	}

	if !currentUser.IsVerified {
		return "", apperrors.Forbidden(
			"Please verify your email address before you can request for an access token.",
		)
	}

	input := &authcontext.CurrentUser{
		Sub:   currentUser.ID,
		Email: currentUser.Email,
		Role:  string(currentUser.Role),
	}

	return service.generateAccessToken(
		input,
	)
}
func (service *AuthService) ResendEmailVerificationToken(
	ctx context.Context,
	payload dto.ForgotPasswordDto,
) (string, error) {
	email := strings.ToLower(
		strings.TrimSpace(payload.Email),
	)

	userExist, err := service.usersService.FindByEmail(ctx, email)

	if err != nil {
		return "", apperrors.NotFound(
			"User not found.",
		)
	}

	if userExist == nil {
		return "", apperrors.NotFound(
			"User not found.",
		)
	}

	if userExist.IsVerified {
		return "", apperrors.Unauthorized(
			"User already verified.",
		)
	}

	var token *tokenschema.Token

	tokenExist, err := service.tokenService.FindTokenByUserIDAndPurpose(
		ctx,
		userExist.ID,
		tokenschema.TokenPurposeEmailVerification,
	)

	if err != nil && !apperrors.IsNotFound(err) {
		return "", err
	}

	if tokenExist != nil {
		if time.Now().UTC().Before(tokenExist.ExpiresAt) {
			token = tokenExist
		} else {
			err = service.tokenService.DeleteToken(
				ctx, tokenExist.Token,
			)

			if err != nil {
				return "", err
			}

			verificationToken, err := service.tokenService.CreateToken(
				ctx,
				tokeninterfaces.TokenCreation{
					UserID:  userExist.ID,
					Purpose: tokenschema.TokenPurposeEmailVerification,
				},
			)

			if err != nil {
				return "", err
			}

			token = verificationToken
		}
	} else {
		verificationToken, err := service.tokenService.CreateToken(
			ctx,
			tokeninterfaces.TokenCreation{
				UserID:  userExist.ID,
				Purpose: tokenschema.TokenPurposeEmailVerification,
			},
		)

		if err != nil {
			return "", err
		}

		token = verificationToken
	}

	err = service.mailService.SendVerificationEmail(
		ctx,
		userExist.Email,
		userExist.FirstName,
		token.Token,
	)

	if err != nil {
		return "", err
	}

	message := fmt.Sprintf(
		"%s, Please check your email for your email verification token.", userExist.FirstName,
	)

	return message, nil
}
func (service *AuthService) LogoutUser(
	ctx context.Context,
	user *authcontext.CurrentUser,
	accessToken string,
	refreshToken string,
) (string, error) {
	if user == nil || user.Sub.IsZero() {
		return "", apperrors.Unauthorized(
			"Invalid user information.",
		)
	}

	_, err := service.refreshTokenService.DeleteRefreshToken(
		ctx,
		refreshToken,
		user.Sub,
	)

	if err != nil {
		return "", err
	}

	expiresAt, err := service.jwtService.GetExpiration(
		accessToken,
	)

	if err != nil {
		return "", apperrors.Unauthorized(
			"Invalid access token",
		)
	}

	err = service.blacklistService.BlacklistToken(
		ctx,
		accessToken,
		expiresAt,
	)

	if err != nil {
		return "", err
	}

	return "User logged out successfully.", nil
}
