package app

import (
	"errors"
	"net/http"

	"github.com/hiroki-pixel/url-shortener/internal/requestcontext"
	"github.com/hiroki-pixel/url-shortener/service"
)

func authMiddleware(sessionService *service.SessionService, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		//認証処理内容。ここが正常にいけば、目的の機能に飛ばすし、でなければ401や500エラーを返す。
		//cookieの取得が実施できるかどうか
		sessionCookie, err := r.Cookie("session_id")
		if errors.Is(err, http.ErrNoCookie) {
			http.Error(w, "認証が必要です", http.StatusUnauthorized)
			return
		}
		//cookie取得時にその他エラー発生時のエラーハンドリング
		if err != nil {
			http.Error(w, "Cookieの取得に失敗しました", http.StatusBadRequest)
			return
		}

		sessionID := sessionCookie.Value

		//serviceのAuthenticateSessionを呼び出して、有効期限内か確認するメソッドの使用
		input := service.AuthenticateSessionInput{
			SessionID: sessionID,
		}

		output, err := sessionService.AuthenticateSession(r.Context(), input)

		// serviceのAuthenticateSessionから返されたエラーごとにHTTPステータスコードとエラーメッセージを返却する
		if errors.Is(err, service.ErrSessionNotFound) {
			//リクエストで受けとったsessionが存在しなかった
			http.Error(w, "認証が必要です", http.StatusUnauthorized)
			return
		}

		if errors.Is(err, service.ErrSessionExpired) {
			//セッションが有効期限切れ
			http.Error(w, "認証が必要です", http.StatusUnauthorized)
			return
		}

		if errors.Is(err, service.ErrDB) {
			//内部DBエラー
			http.Error(w, "DBエラーが発生しました。時間をおいて再度試してください", http.StatusInternalServerError)
			return
		}

		if err != nil {
			//その他のエラーが発生していないかの確認
			http.Error(w, "予期せぬ内部エラーが発生しました。時間をおいて再度試してください", http.StatusInternalServerError)
			return
		}

		//認証が完了したので、リクエストのコンテキストにuser_idを追加

		//コンテキストへの追加の実施
		ctx := requestcontext.WithUserID(r.Context(), output.UserID)

		//作成した新たなコンテキストをリクエストに紐づける
		r = r.WithContext(ctx)

		//新しいコンテキストが紐づけられたリクエストを後続Handlerに渡す。
		next.ServeHTTP(w, r)

	})
}
