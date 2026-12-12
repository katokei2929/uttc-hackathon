// Package seed はデモ用のアカウント・商品・いいね・会話・購入を投入する。
package seed

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"log"

	"github.com/keigo/uttc-hackathon/backend/internal/model"
	"github.com/keigo/uttc-hackathon/backend/internal/repository"
	"github.com/keigo/uttc-hackathon/backend/internal/service"
)

//go:embed images/*.jpg
var images embed.FS

type demoUser struct {
	email, displayName string
}

type demoItem struct {
	seller      int // users の添字
	title       string
	description string
	price       int
	image       string
}

var users = []demoUser{
	{"demo-sakura@example.com", "さくら"},
	{"demo-kenta@example.com", "けんた"},
	{"demo-mio@example.com", "みお"},
}

// 一覧は新しい順に並ぶので、最後のものが先頭に表示される。
var items = []demoItem{
	{1, "クラシック腕時計 レザーベルト", "3年ほど使用したクオーツ式の腕時計です。\n風防に目立つ傷はありません。ベルトに使用感があります。\n電池は今年の春に交換しました。", 9800, "watch.jpg"},
	{0, "キャンバス トートバッグ A4対応", "厚手のキャンバス生地のトートバッグです。\nA4の書類やノートPCが入ります。内ポケット付き。\n数回使用しましたが、汚れはありません。", 1900, "tote.jpg"},
	{2, "デスクライト 電球色", "在宅ワーク用に購入したデスクライトです。\n高さは約40cm、コードの長さは約1.5mです。\n引っ越しのため出品します。動作確認済みです。", 3200, "lamp.jpg"},
	{0, "ワイヤレスヘッドホン ノイズキャンセリング", "1年ほど使用したワイヤレスヘッドホンです。\nノイズキャンセリング対応。バッテリーは満充電で約20時間使えます。\n充電ケーブルと収納ポーチが付属します。", 6800, "headphones.jpg"},
	{1, "ランニングシューズ 26.5cm", "サイズが合わず、室内で試し履きしただけの美品です。\nサイズは26.5cm。箱はありません。", 5400, "sneaker.jpg"},
	{2, "文庫本 5冊セット ミステリー", "読み終えたミステリー小説の文庫本5冊セットです。\nカバーに多少のスレがありますが、書き込みや折れはありません。", 800, "books.jpg"},
	{1, "フィルムカメラ 35mm 動作確認済み", "祖父から譲り受けた35mmフィルムカメラです。\nシャッター、巻き上げ、露出計の動作を確認しています。\nレンズに小さなチリがありますが、写りには影響ありません。", 12800, "camera.jpg"},
	{0, "青いマグカップ 未使用", "いただきものの陶器のマグカップです。未使用のまま保管していました。\n容量は約350ml。電子レンジと食洗機に対応しています。\n箱付きでお届けします。", 1500, "mug.jpg"},
}

// Run はデモデータを投入する。既に投入済みなら何もしない。
// password は全デモアカウントに共通のログイン用パスワード。
func Run(ctx context.Context, password string, auth *service.AuthService, itemRepo *repository.ItemRepository, convRepo *repository.ConversationRepository) error {
	created := make([]*model.User, len(users))
	for i, u := range users {
		user, _, err := auth.Signup(ctx, u.email, password, u.displayName)
		if errors.Is(err, model.ErrEmailTaken) {
			if i == 0 {
				log.Print("seed: demo data already exists; skipping")
				return nil
			}
			return fmt.Errorf("seed: %s exists but earlier demo users did not; remove the demo users and retry", u.email)
		}
		if err != nil {
			return fmt.Errorf("seed: create user %s: %w", u.email, err)
		}
		created[i] = user
	}

	ids := map[string]int64{} // 画像ファイル名 -> 商品 ID
	for _, it := range items {
		data, err := images.ReadFile("images/" + it.image)
		if err != nil {
			return fmt.Errorf("seed: %w", err)
		}
		seller := created[it.seller]
		item := &model.Item{
			Title:       it.title,
			Description: it.description,
			Price:       it.price,
			Seller:      model.UserSummary{ID: seller.ID, DisplayName: seller.DisplayName},
		}
		if err := itemRepo.Create(ctx, item, &model.Image{ContentType: "image/jpeg", Data: data}); err != nil {
			return fmt.Errorf("seed: create item %q: %w", it.title, err)
		}
		ids[it.image] = item.ID
	}

	sakura, kenta, mio := created[0].ID, created[1].ID, created[2].ID

	likes := []struct {
		user int64
		item string
	}{
		{kenta, "mug.jpg"}, {mio, "mug.jpg"},
		{sakura, "camera.jpg"}, {mio, "camera.jpg"},
		{kenta, "headphones.jpg"},
		{sakura, "books.jpg"},
		{mio, "tote.jpg"},
	}
	for _, l := range likes {
		if err := itemRepo.Like(ctx, l.user, ids[l.item]); err != nil {
			return fmt.Errorf("seed: like: %w", err)
		}
	}

	// みお が けんた のカメラについて値下げを相談している会話。AI の返信案を見せる題材になる
	conversation, err := convRepo.FindOrCreate(ctx, ids["camera.jpg"], mio)
	if err != nil {
		return fmt.Errorf("seed: conversation: %w", err)
	}
	messages := []struct {
		sender int64
		body   string
	}{
		{mio, "はじめまして。フィルムカメラに興味があります。レンズのチリは写真に写り込みますか?"},
		{kenta, "お問い合わせありがとうございます。試し撮りした範囲では写り込みはありませんでした。"},
		{mio, "ありがとうございます。10,000円にお値下げいただくことは可能でしょうか?"},
	}
	for _, m := range messages {
		if _, err := convRepo.AddMessage(ctx, conversation, m.sender, m.body); err != nil {
			return fmt.Errorf("seed: message: %w", err)
		}
	}

	// さくら が けんた の腕時計を購入済み(SOLD の表示と購入履歴の例)
	if err := itemRepo.Purchase(ctx, ids["watch.jpg"], sakura); err != nil {
		return fmt.Errorf("seed: purchase: %w", err)
	}

	log.Printf("seed: created %d users and %d items", len(users), len(items))
	return nil
}
