// Package migrations は SQL マイグレーションをバイナリに埋め込む。
//
// ファイルは名前順に一度だけ適用される。適用済みのファイルは書き換えず、
// 変更は新しい番号のファイルとして追加する。1 ファイルにつき 1 文だけ書く
// (MySQL の DDL はトランザクションで巻き戻せないため、途中失敗を避ける)。
package migrations

import "embed"

//go:embed *.sql
var FS embed.FS
