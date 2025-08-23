package http

type contextKey string

const (
	ContextUser        contextKey = "user"
	ContextUserID      contextKey = "userID"
	ContextUserULIDKey contextKey = "userULID"
	ContextRoleID      contextKey = "roleID"
)

// func (a *App) IsAuthenticated(next http.HandlerFunc) http.HandlerFunc {
// 	return func(w http.ResponseWriter, r *http.Request) {

// 		if pkg.UserIDFromContext(r.Context()) != 0 {
// 			next.ServeHTTP(w, r)
// 			return
// 		}

// 		next.ServeHTTP(w, r)
// 	}
// }

// func (a *App) AuthorizeMiddleware(
// 	next http.HandlerFunc,
// 	requiredPermissions []string,
// ) http.HandlerFunc {
// 	return func(w http.ResponseWriter, r *http.Request) {
// 		userID := pkg.UserIDFromContext(r.Context())
// 		if userID == 0 {
// 			Error(w, r, pkg.Errorf(pkg.EUNAUTHORIZED, "Unauthorized Access"))
// 			return
// 		}

// 		hasPermission, err := a.UserService.CheckPermissions(userID, requiredPermissions)
// 		if err != nil || !hasPermission {

// 			Error(w, r, pkg.Errorf(pkg.EFORBIDDEN, "Forbidden"))
// 			return

// 		}

// 		next.ServeHTTP(w, r)
// 	}
// }

// func (s *App) authenticate(next http.Handler) http.Handler {
// 	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
// 		if v := r.Header.Get("Authorization"); strings.HasPrefix(v, "Bearer ") {
// 			tokenString := strings.TrimPrefix(v, "Bearer ")
// 			// ... parse and verify the token

// 			userULID, err := s.UserService.ParseJWT(r.Context(), tokenString)

// 			if err != nil {
// 				if s.l != nil {
// 					s.l.Info("Failed to parse JWT", "JWT", tokenString, "Error", err)
// 				}
// 				Error(w, r, pkg.Errorf(pkg.EUNAUTHORIZED, "Unauthorized Access"))
// 				return
// 			}

// 			user, err := s.UserService.FindUserByULID(r.Context(), userULID)
// 			if err != nil {
// 				Error(w, r, err)
// 				return
// 			}

// 			r = r.WithContext(pkg.NewContextWithUser(r.Context(), user))
// 			next.ServeHTTP(w, r)
// 			return
// 		}

// 		next.ServeHTTP(w, r)
// 	})
// }
