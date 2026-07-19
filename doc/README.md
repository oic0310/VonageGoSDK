# VonageGoSDK ドキュメント

Vonage API の Go 言語向けフル機能 SDK。VonaTrigger プロジェクトのサービス層から抽出・汎用化した Fluent API ベースのライブラリを土台に、他言語の公式 Server SDK(Node.js / Python / Java / .NET 等)と同等の API カバレッジを提供します。

> Vonage 公式の Go SDK([Vonage/vonage-go-sdk](https://github.com/vonage/vonage-go-sdk))は 2024 年にアーカイブされ、6 API のみの対応で開発が停止しています。本 SDK は 2026 年時点の最新 API 仕様(Verify v2、Messages の RCS チャネル、CAMARA Network API 等)に追従しています。

**リポジトリ:** [github.com/oic0310/VonageGoSDK](https://github.com/oic0310/VonageGoSDK)

---

## 目次

- [概要](#概要)
- [インストール](#インストール)
- [クイックスタート](#クイックスタート)
- [認証](#認証)
- [Video API](#video-api)
- [Voice API](#voice-api)
- [Messages API](#messages-api)
- [Verify API](#verify-api)
- [SMS API(レガシー)](#sms-apiレガシー)
- [Webhook 署名検証](#webhook-署名検証)
- [Network API(SIM Swap / Number Verification)](#network-apisim-swap--number-verification)
- [アカウント・番号管理 API](#アカウント番号管理-api)
  - [Account](#account-api) / [Pricing](#pricing-api) / [Numbers](#numbers-api) / [Number Insight](#number-insight-api)
  - [Applications](#applications-api) / [Users](#users-api) / [Subaccounts](#subaccounts-api) / [Redact](#redact-api)
- [移行ガイド](#移行ガイド)
- [アーキテクチャ](#アーキテクチャ)
- [ダイアグラム一覧](#ダイアグラム一覧)

---

## 概要

### 対応 API

| パッケージ | Vonage API | 認証方式 | 主な用途 |
|-----------|------------|---------|---------|
| `pkg/vonage/video` | Video API | JWT | セッション・トークン・録画・配信・シグナリング |
| `pkg/vonage/voice` | Voice API | JWT | 電話発信・NCCO 制御・通話操作 |
| `pkg/vonage/messages` | Messages API | JWT | SMS / MMS / RCS / WhatsApp / Viber / Messenger 送受信 |
| `pkg/vonage/verify` | Verify API | Basic + JWT | 電話番号認証（v2 / legacy v1）・テンプレート管理 |
| `pkg/vonage/sms` | SMS API（レガシー） | Key+Secret / 署名 | 旧 SMS API・リクエスト署名 |
| `pkg/vonage/webhooks` | — | 署名シークレット | 受信 Webhook の JWT 署名検証 |
| `pkg/vonage/network` | Network API (CAMARA) | JWT + OAuth2 | SIM Swap 検知・Number Verification |
| `pkg/vonage/account` | Account API | Key+Secret / Basic | 残高・設定・API シークレット管理 |
| `pkg/vonage/pricing` | Pricing API | Key+Secret | 国別・プレフィックス別料金 |
| `pkg/vonage/numbers` | Numbers API | Key+Secret | 電話番号の検索・購入・設定・解約 |
| `pkg/vonage/numberinsight` | Number Insight API | Key+Secret | 番号情報（Basic/Standard/Advanced） |
| `pkg/vonage/application` | Application API v2 | Basic | Vonage アプリケーション CRUD |
| `pkg/vonage/users` | Users API | JWT | ユーザー管理（CRUD・ページング） |
| `pkg/vonage/subaccounts` | Subaccounts API | Basic | サブアカウント・残高/クレジット振替 |
| `pkg/vonage/redact` | Redact API | Basic | 個人情報の削除申請 |

> **未対応 API:** Conversations / Audit / Media / Reports は他言語 SDK でも対応が分かれている API のため未対応です（必要になった時点で追加予定）。Meetings API と Number Insight v2 は Vonage 側で廃止済みです。

### パッケージ構成

![パッケージ構成図](https://www.plantuml.com/plantuml/proxy?src=https://raw.githubusercontent.com/oic0310/VonageGoSDK/develop/doc/diagrams/architecture.puml)

```
VonageGoSDK/
├── pkg/vonage/              # SDK 本体（公開パッケージ）
│   ├── auth.go              #   JWT 生成・RSA 鍵パース
│   ├── client.go            #   統合クライアント
│   ├── rest.go              #   共通 REST ヘルパー（APIClient / 認証方式）
│   ├── errors.go            #   エラー型（RFC 7807 パース）
│   ├── video/               #   Video API（セッション・トークン・録画・配信）
│   ├── voice/               #   Voice API（発信・NCCO・通話操作）
│   ├── messages/            #   Messages API（SMS/MMS/RCS/WhatsApp/Viber/Messenger）
│   ├── verify/              #   Verify API（v2 + legacy v1・テンプレート）
│   ├── sms/                 #   SMS API（レガシー・リクエスト署名）
│   ├── webhooks/            #   受信 Webhook の JWT 署名検証
│   ├── network/             #   Network API（SIM Swap / Number Verification）
│   ├── account/             #   Account API（残高・設定・シークレット）
│   ├── pricing/             #   Pricing API
│   ├── numbers/             #   Numbers API
│   ├── numberinsight/       #   Number Insight API
│   ├── application/         #   Application API v2
│   ├── users/               #   Users API
│   ├── subaccounts/         #   Subaccounts API
│   └── redact/              #   Redact API
├── service/                 # 後方互換ラッパー（VonaTrigger 移行用・自己完結）
│   ├── types.go
│   ├── vonage_voice_v2.go
│   ├── vonage_messages_v2.go
│   ├── vonage_video_v2.go
│   └── vonage_verify_v2.go
├── internal/service/        # 旧 import パス向けエイリアス（Deprecated）
├── doc/                     # 本ドキュメント・PlantUML ダイアグラム
├── go.mod
└── README.md
```

### 設計原則

- **Fluent API** — メソッドチェーンで直感的に構築
- **Functional Options** — `WithXxx()` パターンで柔軟な設定
- **後方互換ラッパー** — 既存コードを壊さずに段階移行
- **ゼロ依存コア** — 標準ライブラリ + JWT + zerolog のみ

---

## インストール

```bash
go get github.com/oic0310/VonageGoSDK
```

### 依存関係

```
github.com/golang-jwt/jwt/v5  # JWT 生成
github.com/google/uuid         # UUID 生成
github.com/rs/zerolog           # 構造化ログ
```

---

## クイックスタート

### SMS を送る（最短コード）

```go
package main

import (
    "context"
    "fmt"

    vonage "github.com/oic0310/VonageGoSDK/pkg/vonage"
    "github.com/oic0310/VonageGoSDK/pkg/vonage/messages"
)

func main() {
    creds, _ := vonage.NewCredentials(
        vonage.WithApplication("your-app-id", yourPrivateKeyPEM),
        vonage.WithPhoneNumber("81501234567"),
    )
    client, _ := messages.NewClientFromCredentials(creds)

    resp, _ := client.SendSMS(context.Background(), "81901234567", "Hello from VonageGoSDK!")
    fmt.Println("Sent:", resp.MessageUUID)
}
```

### 電話をかけて日本語で話す

```go
package main

import (
    "context"
    "fmt"

    vonage "github.com/oic0310/VonageGoSDK/pkg/vonage"
    "github.com/oic0310/VonageGoSDK/pkg/vonage/voice"
)

func main() {
    creds, _ := vonage.NewCredentials(
        vonage.WithApplication("your-app-id", yourPrivateKeyPEM),
        vonage.WithPhoneNumber("81501234567"),
    )
    client, _ := voice.NewClientFromCredentials(creds)

    ncco := voice.TalkJapanese("こんにちは！VonageGoSDK からの発信です。")
    resp, _ := client.CreateCallWithNCCO(
        context.Background(), "81901234567", ncco,
        "https://example.com/event",
    )
    fmt.Println("Call UUID:", resp.UUID)
}
```

---

## 認証

すべての API は `vonage.Credentials` を起点に認証情報を管理します。

### 認証フロー

![認証フロー](https://www.plantuml.com/plantuml/proxy?src=https://raw.githubusercontent.com/oic0310/VonageGoSDK/develop/doc/diagrams/auth-flow.puml)

### Credentials の作成

```go
import vonage "github.com/oic0310/VonageGoSDK/pkg/vonage"

// JWT 認証（Video / Voice / Messages API 用）
creds, err := vonage.NewCredentials(
    vonage.WithApplication("app-id", privateKeyPEM),
    vonage.WithPhoneNumber("81501234567"),        // 発信元番号（任意）
)

// Basic 認証（Verify API v1 用）
creds, err := vonage.NewCredentials(
    vonage.WithAPIKey("api-key", "api-secret"),
)

// 両方（Verify v1 + v2 対応）
creds, err := vonage.NewCredentials(
    vonage.WithApplication("app-id", privateKeyPEM),
    vonage.WithAPIKey("api-key", "api-secret"),
    vonage.WithPhoneNumber("81501234567"),
)
```

### RSA 秘密鍵の読み込み

```go
// ファイルから読み込み
keyBytes, _ := os.ReadFile("private.key")
privateKeyPEM := string(keyBytes)

// 環境変数から
privateKeyPEM := os.Getenv("VONAGE_PRIVATE_KEY")

// 直接パース
rsaKey, err := vonage.ParseRSAPrivateKey(privateKeyPEM)
creds, _ := vonage.NewCredentials(
    vonage.WithApplication("app-id", ""),
    vonage.WithPrivateKey(rsaKey),
)
```

### JWT の手動生成

```go
jwtGen := vonage.NewJWTGenerator(appID, rsaPrivateKey)

// API 呼び出し用（5 分間有効）
token, err := jwtGen.GenerateAPIJWT()

// カスタム TTL + 追加クレーム
token, err := jwtGen.GenerateJWT(24*time.Hour, vonage.JWTClaims{
    "sub": "user123",
})
```

### Credentials のチェック

```go
creds.HasApplication()  // AppID + 秘密鍵が設定済みか
creds.HasAPIKey()       // APIKey + Secret が設定済みか
```

---

## Video API

ビデオセッションの作成、トークン生成、録画・ブロードキャスト管理を行います。

### セッション管理シーケンス

![Video APIシーケンス](https://www.plantuml.com/plantuml/proxy?src=https://raw.githubusercontent.com/oic0310/VonageGoSDK/develop/doc/diagrams/video-session-sequence.puml)

### クライアント作成

```go
import "github.com/oic0310/VonageGoSDK/pkg/vonage/video"

client, err := video.NewClientFromCredentials(creds)
```

### セッション作成

```go
// 自動リレーセッション（デフォルト）
session, err := client.CreateSession(nil)

// P2P セッション
session, err := client.CreateSession(&video.CreateSessionOptions{
    MediaMode: video.MediaModeRelayed,
})

// 特定地域のセッション
session, err := client.CreateSession(&video.CreateSessionOptions{
    Location: "ap-northeast-1",
})
```

### トークン生成（Fluent Builder）

```go
// Publisher トークン
token, err := client.GenerateToken(session.SessionID).
    Role(video.RolePublisher).
    ExpireTime(time.Now().Add(2 * time.Hour)).
    Data("userName=田中太郎").
    Build()

// Subscriber トークン（閲覧のみ）
token, err := client.GenerateToken(session.SessionID).
    Role(video.RoleSubscriber).
    Build()

// Moderator トークン
token, err := client.GenerateToken(session.SessionID).
    Role(video.RoleModerator).
    Build()
```

### セッション + トークンの一括作成

```go
// よくあるパターン：セッション作成 → トークン発行
session, err := client.CreateSession(nil)
token, err := client.GenerateToken(session.SessionID).
    Role(video.RolePublisher).
    Build()

fmt.Println("Session:", session.SessionID)
fmt.Println("Token:", token)
```

### 録画制御

```go
// 録画開始
recording, err := client.StartRecording(ctx, sessionID, nil)

// 録画停止
recording, err := client.StopRecording(ctx, recording.ID)

// 録画一覧
recordings, err := client.ListRecordings(ctx, sessionID)
```

### ブロードキャスト（ライブ配信）

```go
broadcast, err := client.StartBroadcast(ctx, sessionID, &video.BroadcastOptions{
    Outputs: video.BroadcastOutputs{
        HLS: &video.HLSConfig{},
    },
})
```


### シグナリング・モデレーション

```go
// セッション参加者全員へシグナル送信（アプリ内チャット等）
client.Signal(ctx, sessionID, "chat", `{"text":"hello"}`)

// 特定コネクションだけへ送信
client.SignalConnection(ctx, sessionID, connectionID, "chat", "data")

// 強制切断
client.ForceDisconnect(ctx, sessionID, connectionID)

// ミュート制御
client.MuteStream(ctx, sessionID, streamID)   // 特定ストリームをミュート
client.MuteAll(ctx, sessionID, nil)           // 全員ミュート（除外ストリーム指定可）
client.DisableForceMute(ctx, sessionID)       // 強制ミュートモード解除

// ストリーム情報
streams, err := client.ListStreams(ctx, sessionID)
stream, err := client.GetStream(ctx, sessionID, streamID)
```

### アーカイブ詳細 API

`StartRecording` 系は簡易エイリアスです。細かいオプションはアーカイブ API を直接使います。

```go
archive, err := client.StartArchive(ctx, sessionID, &video.ArchiveOptions{
    Name:       "meeting-2026-07-19",
    Resolution: "1280x720",
    OutputMode: video.OutputModeComposed,  // 1 ファイルに合成 / Individual で個別
})

client.StopArchive(ctx, archive.ID)
list, err := client.ListArchives(ctx, &video.ListArchiveOptions{SessionID: sessionID})
client.GetArchive(ctx, archive.ID)
client.DeleteArchive(ctx, archive.ID)
```

### SIP 接続

```go
resp, err := client.DialSIP(ctx, &video.SIPDialOptions{
    SessionID: sessionID,
    Token:     token,
    SIP: video.SIPOptions{
        URI: "sip:user@sip.example.com;transport=tls",
    },
})
```

---

## Voice API

電話の発信、NCCO による通話制御、通話中操作（TTS 注入、ミュート等）、ASR 処理を行います。

### クライアント作成

```go
import "github.com/oic0310/VonageGoSDK/pkg/vonage/voice"

client, err := voice.NewClientFromCredentials(creds)
```

### 電話発信

2 つの発信方式があります。

#### Answer URL 方式

Vonage がユーザー応答時にサーバーの Answer URL を呼び出し、サーバーが NCCO を返すパターンです。

![Answer URL方式](https://www.plantuml.com/plantuml/proxy?src=https://raw.githubusercontent.com/oic0310/VonageGoSDK/develop/doc/diagrams/voice-answer-url.puml)

```go
resp, err := client.CreateCallToPhone(ctx, "81901234567",
    "https://example.com/answer",
    "https://example.com/event",
)
```

#### インライン NCCO 方式

発信時に NCCO を直接指定するパターンです。Webhook サーバー不要で簡潔です。

![AI通話シーケンス](https://www.plantuml.com/plantuml/proxy?src=https://raw.githubusercontent.com/oic0310/VonageGoSDK/develop/doc/diagrams/voice-call-sequence.puml)

```go
ncco := voice.TalkJapanese("お電話ありがとうございます。")
resp, err := client.CreateCallWithNCCO(ctx, "81901234567", ncco,
    "https://example.com/event",
)
```

### NCCO Builder（Fluent API）

NCCO（Nexmo Call Control Object）は通話の動作を定義する JSON 配列です。Builder パターンで型安全に構築できます。

![NCCO Builder構造](https://www.plantuml.com/plantuml/proxy?src=https://raw.githubusercontent.com/oic0310/VonageGoSDK/develop/doc/diagrams/ncco-builder.puml)

#### 基本的な組み立て方

```go
ncco := voice.NewNCCO().
    Talk("お電話ありがとうございます。").Japanese().BargeIn().Done().
    Input().Speech().EventURL("https://example.com/input").
        EndOnSilence(1.5).StartTimeout(5).MaxDuration(30).Done().
    Build()
```

このコードは以下の JSON を生成します：

```json
[
  {
    "action": "talk",
    "text": "お電話ありがとうございます。",
    "voiceName": "Mizuki",
    "language": "ja-JP",
    "bargeIn": true
  },
  {
    "action": "input",
    "type": ["speech"],
    "eventUrl": ["https://example.com/input"],
    "eventMethod": "POST",
    "endOnSilence": 1.5,
    "startTimeout": 5,
    "maxDuration": 30
  }
]
```

#### Talk アクション（TTS）

```go
voice.NewNCCO().
    Talk("Hello!").
        VoiceName("Amy").         // ボイス名
        Language("en-GB").        // 言語
        Style(1).                 // スタイル番号
        Premium().                // プレミアムボイス有効
        Level(0).                 // 音量 (-1 〜 1)
        BargeIn().                // 割り込み許可
        Loop(2).                  // 繰り返し回数
    Done().
    Build()

// 日本語ショートカット（VoiceName=Mizuki, Language=ja-JP を自動設定）
voice.NewNCCO().Talk("こんにちは").Japanese().Done().Build()
```

#### Stream アクション（音声ファイル再生）

```go
voice.NewNCCO().
    Stream("https://example.com/audio.mp3").
        Level(0).
        BargeIn().
        Loop(1).
    Done().
    Build()
```

#### Input アクション（音声認識 / DTMF）

```go
// 音声認識（ASR）
voice.NewNCCO().
    Input().
        Speech().                              // 音声入力を有効化
        EventURL("https://example.com/input"). // 結果送信先
        EndOnSilence(1.5).                     // 1.5 秒無音で終了
        StartTimeout(5).                       // 5 秒以内に話し始める
        MaxDuration(30).                       // 最大 30 秒
    Done().
    Build()

// DTMF（電話のプッシュボタン）
voice.NewNCCO().
    Input().
        DTMF().
        MaxDigits(4).
        SubmitOnHash().  // # キーで送信
        TimeOut(10).
        EventURL("https://example.com/dtmf").
    Done().
    Build()

// 音声 + DTMF 同時受付
voice.NewNCCO().
    Input().SpeechAndDTMF().EventURL(url).Done().
    Build()
```

#### Record アクション（録音）

```go
voice.NewNCCO().
    Record().
        Format("mp3").
        BeepStart().                              // 録音開始ビープ
        EndOnKey("#").                             // # キーで停止
        EndOnSilence(3).                          // 3 秒無音で停止
        EventURL("https://example.com/recording").
        Split().                                  // 通話分割録音
        Channels(2).
    Done().
    Build()
```

#### Notify アクション

```go
voice.NewNCCO().
    Notify("https://example.com/notify", map[string]interface{}{
        "event": "call_started",
        "spotId": "spot-001",
    }).
    Build()
```

#### 複合パターン（実際のユースケース）

```go
// AI 通話パターン：挨拶 → 音声入力待ち → 録音
ncco := voice.NewNCCO().
    Talk("お電話ありがとうございます。ご用件をどうぞ。").Japanese().BargeIn().Done().
    Input().Speech().EventURL(inputURL).
        EndOnSilence(1.5).StartTimeout(5).MaxDuration(30).Done().
    Record().Format("mp3").EventURL(recordURL).EndOnSilence(5).Done().
    Talk("ありがとうございました。失礼いたします。").Japanese().Done().
    Build()
```

### ショートカット関数

よく使うパターンを 1 行で生成できます。

```go
// 日本語 TTS のみ
ncco := voice.TalkJapanese("こんにちは！")

// 日本語 TTS → 音声入力
ncco := voice.TalkAndInputJapanese("ご用件をどうぞ。", inputEventURL)

// 音声ファイル再生 → 音声入力
ncco := voice.StreamAndInput(pollyAudioURL, inputEventURL, 1.5)

// 汎用：TTS → 音声入力（言語・ボイス指定）
ncco := voice.TalkAndInput("Hello!", "en-US", "Amy", inputEventURL, 2.0)
```

### 通話中操作

```go
// 通話情報の取得
info, err := client.GetCallInfo(ctx, callUUID)

// ミュート / ミュート解除
client.MuteCall(ctx, callUUID)
client.UnmuteCall(ctx, callUUID)

// イヤーマフ（相手の音声を聞こえなくする）
client.EarmuffCall(ctx, callUUID)
client.UnearmuffCall(ctx, callUUID)

// 通話中に TTS を注入
client.TalkIntoCall(ctx, callUUID, "新しいヒントです！", "Mizuki", 1)
client.StopTalk(ctx, callUUID)

// 通話中に音声ストリームを注入
client.StreamIntoCall(ctx, callUUID, "https://example.com/hint.mp3", 1)
client.StopStream(ctx, callUUID)

// DTMF 送信
client.SendDTMF(ctx, callUUID, "1234")

// 通話転送（新しい NCCO URL へ）
client.TransferCall(ctx, callUUID, "https://example.com/new-answer")

// 通話終了
client.HangupCall(ctx, callUUID)
```

### ASR 結果の処理

Vonage の音声認識結果を Webhook で受け取った際のヘルパーです。

```go
// Webhook ハンドラ内で
var asr voice.ASRResult
if err := json.NewDecoder(r.Body).Decode(&asr); err != nil {
    // エラー処理
}

// 音声認識結果があるか
if asr.HasSpeech() {
    transcript := asr.BestTranscript() // 最高信頼度のテキスト
    fmt.Println("ユーザー発話:", transcript)
}

// DTMF 入力があるか
if asr.HasDTMF() {
    digits := asr.DTMFDigits
    fmt.Println("DTMF:", digits)
}
```

### 通話イベントの判定

```go
var event voice.CallEvent
json.NewDecoder(r.Body).Decode(&event)

if event.IsTerminal() {
    fmt.Println("通話終了:", event.Status)
}
```

---

## Messages API

SMS / MMS / WhatsApp / Viber などのマルチチャネルメッセージ送受信を統一 API で行います。

### SMS 送受信シーケンス

![Messages APIシーケンス](https://www.plantuml.com/plantuml/proxy?src=https://raw.githubusercontent.com/oic0310/VonageGoSDK/develop/doc/diagrams/messages-sequence.puml)

### クライアント作成

```go
import "github.com/oic0310/VonageGoSDK/pkg/vonage/messages"

client, err := messages.NewClientFromCredentials(creds)
```

### SMS 送信

```go
// シンプルな SMS
resp, err := client.SendSMS(ctx, "81901234567", "こんにちは！")
fmt.Println("Message UUID:", resp.MessageUUID)

// 送信元番号を指定
resp, err := client.SendSMSFrom(ctx, "81501234567", "81901234567", "ヒントです！")

// オプション付き
resp, err := client.SendSMS(ctx, "81901234567", "追跡用メッセージ",
    messages.WithClientRef("hint-spot-001"),      // ステータス追跡用 ID
    messages.WithWebhookURL("https://example.com/status"), // Webhook URL 上書き
)
```

### Message Builder（Fluent API）

チャネルやコンテンツタイプを柔軟に組み立てられます。

```go
// SMS テキスト
resp, err := client.NewMessage().
    To("81901234567").
    SMS().
    Text("謎解きのヒントです！").
    ClientRef("conv-abc123").
    Send(ctx)

// WhatsApp 画像
resp, err := client.NewMessage().
    To("81901234567").
    WhatsApp().
    Image("https://example.com/clue.jpg", "謎の手がかり").
    Send(ctx)

// Viber テキスト
resp, err := client.NewMessage().
    To("81901234567").
    Viber().
    Text("Viber からのメッセージです！").
    Send(ctx)

// WhatsApp 音声
resp, err := client.NewMessage().
    To("81901234567").
    WhatsApp().
    Audio("https://example.com/voice-hint.mp3").
    Send(ctx)

// ファイル送信
resp, err := client.NewMessage().
    To("81901234567").
    WhatsApp().
    File("https://example.com/report.pdf", "レポート.pdf").
    Send(ctx)
```

### マルチチャネル便利メソッド

```go
// WhatsApp テキスト
client.SendWhatsApp(ctx, "81901234567", "WhatsApp メッセージ")

// WhatsApp 画像
client.SendWhatsAppImage(ctx, "81901234567", "https://example.com/map.jpg", "地図")

// MMS 画像
client.SendMMS(ctx, "81901234567", "https://example.com/clue.jpg", "手がかり")
```


### RCS / Messenger / リッチメッセージ

```go
// RCS テキスト（From には RCS エージェント ID を指定）
resp, err := client.NewMessage().
    From("MyRCSAgent").
    To("81901234567").
    RCS().
    Text("RCS メッセージです").
    Send(ctx)

// Facebook Messenger
resp, err := client.NewMessage().
    From("page-id").
    To("recipient-psid").
    Messenger().
    Text("Hello from Messenger!").
    Send(ctx)

// WhatsApp テンプレート（事前承認済みテンプレート）
resp, err := client.NewMessage().
    To("81901234567").
    WhatsApp().
    Template("verify_code", "ja", "123456").
    Send(ctx)

// WhatsApp 位置情報
resp, err := client.NewMessage().
    To("81901234567").
    WhatsApp().
    Location(35.6812, 139.7671, "東京駅", "東京都千代田区丸の内1丁目").
    Send(ctx)

// その他: Vcard(url) / Sticker(url) / StickerID(id) / Custom(payload)
```

### 配信オプション（TTL / Webhook / フェイルオーバー）

RCS が届かない端末に SMS で自動フェイルオーバーする例:

```go
resp, err := client.NewMessage().
    To("81901234567").
    From("MyRCSAgent").
    RCS().
    Text("重要なお知らせ").
    TTL(600).                                     // 600 秒で配信を打ち切り
    WebhookURL("https://example.com/status").     // ステータス Webhook 上書き
    WebhookVersion("v1").
    Failover(
        client.NewMessage().To("81901234567").SMS().Text("重要なお知らせ").Request(),
    ).
    Send(ctx)
```

### メッセージの状態更新

```go
// WhatsApp / RCS の受信メッセージを既読にする
client.MarkAsRead(ctx, messageUUID)

// RCS 送信済みメッセージの取り消し
client.RevokeMessage(ctx, messageUUID)
```

### Webhook ハンドリング

![Webhookハンドリングフロー](https://www.plantuml.com/plantuml/proxy?src=https://raw.githubusercontent.com/oic0310/VonageGoSDK/develop/doc/diagrams/webhook-handling.puml)

#### net/http 向けハンドラー

```go
handler := messages.NewWebhookHandler().
    OnInbound(func(msg *messages.InboundMessage) error {
        fmt.Printf("受信: %s → %s\n", msg.From, msg.Text)
        fmt.Printf("チャネル: %s, タイプ: %s\n", msg.Channel, msg.MessageType)

        // 画像メッセージの場合
        if msg.Image != nil {
            fmt.Printf("画像 URL: %s\n", msg.Image.URL)
        }
        return nil
    }).
    OnStatus(func(status *messages.MessageStatus) error {
        fmt.Printf("ステータス: %s → %s\n", status.MessageUUID, status.Status)

        if status.Status.IsFailed() {
            fmt.Printf("エラー: %s\n", status.Error.Detail)
        }
        if status.Status.IsDelivered() {
            fmt.Println("配信完了！")
        }
        return nil
    }).
    OnLegacySMS(func(sms *messages.InboundSMS) error {
        // 旧 SMS API フォーマットの処理
        fmt.Printf("旧形式 SMS: %s → %s\n", sms.MSISDN, sms.Text)
        return nil
    })

// HTTP ルーター登録
http.HandleFunc("/webhooks/sms/inbound", handler.HandleInbound())
http.HandleFunc("/webhooks/sms/status", handler.HandleStatus())
```

#### Echo / Gin フレームワーク向けパーサー

```go
// Echo ハンドラ内で
func handleInbound(c echo.Context) error {
    body, _ := io.ReadAll(c.Request().Body)

    // 新旧フォーマット自動判別
    msg, err := messages.ParseInboundMessage(body)
    if err != nil {
        return c.NoContent(http.StatusOK)
    }

    fmt.Printf("From: %s, Text: %s\n", msg.From, msg.Text)
    return c.NoContent(http.StatusOK)
}
```

### ステータス定数と判定

```go
messages.StatusSubmitted  // "submitted" — 送信済み
messages.StatusDelivered  // "delivered" — 配信完了
messages.StatusRead       // "read"      — 既読
messages.StatusRejected   // "rejected"  — 拒否
messages.StatusFailed     // "failed"    — 失敗

status.Status.IsDelivered()  // delivered or read
status.Status.IsFailed()     // rejected or failed
status.Status.IsTerminal()   // 最終状態か（上記いずれか）
```

### チャネル定数

```go
messages.ChannelSMS        // "sms"
messages.ChannelMMS        // "mms"
messages.ChannelWhatsApp   // "whatsapp"
messages.ChannelViber      // "viber_service"
messages.ChannelMessenger  // "messenger"
messages.ChannelRCS        // "rcs"
```

---

## Verify API

電話番号認証を行います。v1（レガシー）と v2（マルチチャネル）の両方に対応し、統一インターフェースで利用できます。

### 電話番号認証シーケンス

![Verify APIシーケンス](https://www.plantuml.com/plantuml/proxy?src=https://raw.githubusercontent.com/oic0310/VonageGoSDK/develop/doc/diagrams/verify-sequence.puml)

### クライアント作成

```go
import "github.com/oic0310/VonageGoSDK/pkg/vonage/verify"

// v1 のみ（Basic Auth）
creds, _ := vonage.NewCredentials(
    vonage.WithAPIKey("api-key", "api-secret"),
)
client, err := verify.NewClientFromCredentials(creds,
    verify.WithBrand("MyApp"),
    verify.WithLocale("ja-jp"),
    verify.WithCodeLength(6),
)

// v1 + v2 両対応
creds, _ := vonage.NewCredentials(
    vonage.WithAPIKey("api-key", "api-secret"),
    vonage.WithApplication("app-id", privateKeyPEM),
)
client, err := verify.NewClientFromCredentials(creds)
```

### 基本フロー

```go
ctx := context.Background()

// Step 1: 認証開始（SMS でコード送信）
result, err := client.StartVerification(ctx, "81901234567", nil)
if err != nil {
    log.Fatal(err)
}
requestID := result.RequestID  // → DB に保存

// Step 2: ユーザーがコードを入力
userCode := "123456"

// Step 3: コード検証
check, err := client.CheckVerification(ctx, requestID, userCode)
if err != nil {
    log.Fatal(err)
}

if check.Verified {
    fmt.Println("電話番号認証成功！")
    // → ユーザー情報を更新
} else {
    fmt.Printf("認証失敗（ステータス: %s）\n", check.Status)
}
```

### カスタムオプション（v1）

```go
result, err := client.StartVerification(ctx, "81901234567", &verify.StartOptions{
    Brand:      "VonaTrigger",
    CodeLength: 4,                  // 4 桁コード
    Locale:     "ja-jp",            // 日本語 SMS
    PINExpiry:  300,                // 5 分で有効期限切れ
    WorkflowID: verify.WorkflowSMS, // SMS のみ（音声通話なし）
})
```

### Verify v2（マルチチャネルフォールバック）

SMS → WhatsApp → 音声の順に自動フォールバックします。

```go
result, err := client.StartVerification(ctx, "81901234567", &verify.StartOptions{
    Brand: "VonaTrigger",
    V2Channels: []verify.V2Channel{
        verify.V2ChannelSMS,       // まず SMS
        verify.V2ChannelWhatsApp,  // 60 秒後に WhatsApp
        verify.V2ChannelVoice,     // さらに 60 秒後に音声通話
    },
    ChannelTimeout: 60,  // チャネル切り替えまでの秒数
})

// チェックは v1 と同じ
check, err := client.CheckVerification(ctx, result.RequestID, code)
```

### 認証のキャンセル

```go
err := client.CancelVerification(ctx, requestID)
```

### v1 / v2 を明示的に指定

通常は `StartVerification()` がオプションに応じて自動選択しますが、明示指定も可能です。

```go
// 明示的に v1 を使用
result, err := client.StartV1(ctx, "81901234567", opts)
check, err := client.CheckV1(ctx, requestID, code)

// 明示的に v2 を使用
result, err := client.StartV2(ctx, "81901234567", opts)
check, err := client.CheckV2(ctx, requestID, code)
```

### v1 Workflow ID 一覧

| 定数 | ID | フロー |
|------|----|--------|
| `WorkflowSMSTTSTTS` | 1 | SMS → 音声 → 音声（デフォルト） |
| `WorkflowSMSSMSTTS` | 2 | SMS → SMS → 音声 |
| `WorkflowTTSTTSTTS` | 3 | 音声 → 音声 → 音声 |
| `WorkflowSMSSMS` | 4 | SMS → SMS |
| `WorkflowSMSTTS` | 5 | SMS → 音声 |
| `WorkflowSMS` | 6 | SMS のみ |
| `WorkflowTTS` | 7 | 音声のみ |

### v2 チャネル一覧

| 定数 | 説明 |
|------|------|
| `V2ChannelSMS` | SMS |
| `V2ChannelWhatsApp` | WhatsApp |
| `V2ChannelVoice` | 音声通話 |
| `V2ChannelEmail` | メール |
| `V2ChannelSilentAuth` | サイレント認証 |

---

## SMS API（レガシー）

新規開発では [Messages API](#messages-api) が推奨ですが、既存システムとの互換やリクエスト署名が必要な場合はレガシー SMS API を使います。

```go
import "github.com/oic0310/VonageGoSDK/pkg/vonage/sms"

creds, _ := vonage.NewCredentials(vonage.WithAPIKey("api-key", "api-secret"))
client, _ := sms.NewClientFromCredentials(creds)

resp, err := client.SendSMS(ctx, "VONAGE", "81901234567", "こんにちは！",
    sms.WithType(sms.MessageTypeUnicode), // 日本語は unicode
    sms.WithClientRef("campaign-001"),
    sms.WithStatusReport(true),           // 配信レポートを受け取る
)
if err != nil {
    // ステータス != "0" は *sms.MessageError として返る
}
fmt.Println("Message ID:", resp.Messages[0].MessageID)
```

### リクエスト署名

```go
// 署名付き送信（api_secret の代わりに sig + timestamp を送る）
client, _ := sms.NewClientFromCredentials(creds,
    sms.WithSignatureSecret("signature-secret", sms.SignatureMD5Hash),
)

// 受信 Webhook / 配信レポートの署名検証
if !sms.VerifySignature(r.URL.Query(), "signature-secret", sms.SignatureMD5Hash) {
    http.Error(w, "invalid signature", http.StatusUnauthorized)
    return
}
```

署名方式: `SignatureMD5Hash`（連結+MD5）/ `SignatureHMACMD5` / `SignatureHMACSHA1` / `SignatureHMACSHA256` / `SignatureHMACSHA512`

---

## Webhook 署名検証

Messages / Voice の受信 Webhook には、署名シークレットで HS256 署名された JWT が `Authorization: Bearer` ヘッダーに付与されます。改ざん・なりすまし防止のため必ず検証してください。

```go
import "github.com/oic0310/VonageGoSDK/pkg/vonage/webhooks"

func inboundHandler(w http.ResponseWriter, r *http.Request) {
    claims, body, err := webhooks.VerifyRequest(r, os.Getenv("VONAGE_SIGNATURE_SECRET"))
    if err != nil {
        w.WriteHeader(http.StatusUnauthorized)
        return
    }

    // claims.APIKey で送信元アカウントを確認できる
    // body は検証済みの生ボディ（payload_hash 照合済み）
    msg, _ := messages.ParseInboundMessage(body)
    fmt.Println("From:", msg.From, "APIKey:", claims.APIKey)
    w.WriteHeader(http.StatusOK)
}
```

- `VerifyJWT(token, secret)` — トークン単体の検証（HS256 以外のアルゴリズムは拒否）
- `VerifyPayloadHash(claims, body)` — ボディの SHA-256 ハッシュ照合
- `VerifyRequest(r, secret)` — 上記をまとめて実行し、検証済みボディを返す

---

## Network API（SIM Swap / Number Verification）

通信キャリアのネットワーク情報を利用する CAMARA 標準 API です。アカウント乗っ取り・スミッシング対策などの不正検知に使います。

> ⚠️ Network API の利用には Vonage での事前申請（Network Registry）が必要です。

### SIM Swap 検知

```go
import "github.com/oic0310/VonageGoSDK/pkg/vonage/network"

// アプリケーション認証（JWT）が必要
client, _ := network.NewSIMSwapClientFromCredentials(creds)

// 直近 240 時間以内に SIM 交換されたか
swapped, err := client.Check(ctx, "+819012345678", 240)
if swapped {
    // SMS OTP の送信を保留するなどの対策
}

// 最後に SIM 交換された日時を取得
changedAt, err := client.RetrieveDate(ctx, "+819012345678")
```

OAuth2 CIBA フロー（`bc-authorize` → `token`）は内部で自動実行されます。

### Number Verification

端末のモバイル回線経由で電話番号を検証する 3-legged フローです（SMS 不要の本人確認）。

```go
client, _ := network.NewNumberVerificationClientFromCredentials(creds)

// 1. ユーザーの端末（モバイル回線）を認可 URL へリダイレクト
authURL := client.AuthURL("https://example.com/callback", "state123")

// 2. コールバックで受け取った code をアクセストークンに交換
token, err := client.ExchangeCode(ctx, code, "https://example.com/callback")

// 3. 番号を検証（ネットワークが「この回線の番号か」を判定）
verified, err := client.Verify(ctx, token, "+819012345678")
```

低レベルの OAuth 操作は `network.OAuthClient`（`Authorize` / `ExchangeCIBA` / `ExchangeAuthorizationCode` / `RequestCIBAToken`）で直接行えます。

---

## アカウント・番号管理 API

### Account API

残高・アカウント設定・API シークレットを管理します。

```go
import "github.com/oic0310/VonageGoSDK/pkg/vonage/account"

client, _ := account.NewClientFromCredentials(creds)

// 残高照会
balance, _ := client.GetBalance(ctx)
fmt.Printf("残高: EUR %.4f (自動リロード: %v)\n", balance.Value, balance.AutoReload)

// デフォルト Webhook URL の設定
client.UpdateSettings(ctx, &account.SettingsRequest{
    MOCallbackURL: "https://example.com/inbound",
    DRCallbackURL: "https://example.com/dlr",
})

// API シークレットのローテーション
secrets, _ := client.ListSecrets(ctx)
client.CreateSecret(ctx, "NewSecret123!")
client.DeleteSecret(ctx, oldSecretID)
```

### Pricing API

```go
import "github.com/oic0310/VonageGoSDK/pkg/vonage/pricing"

client, _ := pricing.NewClientFromCredentials(creds)

jp, _ := client.GetCountryPricing(ctx, pricing.TypeSMS, "JP")   // 国別料金
pre, _ := client.GetPrefixPricing(ctx, pricing.TypeVoice, "81") // プレフィックス別
all, _ := client.GetFullPricing(ctx, pricing.TypeSMS)           // 全国一覧
```

### Numbers API

電話番号の検索・購入・設定・解約を行います。

```go
import "github.com/oic0310/VonageGoSDK/pkg/vonage/numbers"

client, _ := numbers.NewClientFromCredentials(creds)

// 購入可能な番号を検索
res, _ := client.Search(ctx, "JP", &numbers.SearchOptions{
    Type:     numbers.TypeMobileLVN,
    Features: "SMS,VOICE",
})

// 購入 → Webhook 設定 → 解約
client.Buy(ctx, "JP", "81501234567", "")
client.Update(ctx, "JP", "81501234567", &numbers.UpdateOptions{
    MOHTTPURL: "https://example.com/inbound",
    AppID:     "your-app-id",
})
client.Cancel(ctx, "JP", "81501234567", "")

// 保有番号一覧
owned, _ := client.List(ctx, nil)
```

### Number Insight API

電話番号の有効性・キャリア・ローミング状態を調べます。

```go
import "github.com/oic0310/VonageGoSDK/pkg/vonage/numberinsight"

client, _ := numberinsight.NewClientFromCredentials(creds)

basic, _ := client.Basic(ctx, "819012345678", nil)     // 国・フォーマット
std, _ := client.Standard(ctx, "819012345678", nil)    // + キャリア・ポート状況
adv, _ := client.Advanced(ctx, "819012345678", nil)    // + 有効性・到達性・ローミング

// Advanced 非同期（結果は callback URL へ POST される）
async, _ := client.AdvancedAsync(ctx, "819012345678", "https://example.com/ni", nil)
```

### Applications API

Vonage アプリケーション（Voice / Messages / RTC / Verify 等の設定）を CRUD します。

```go
import "github.com/oic0310/VonageGoSDK/pkg/vonage/application"

client, _ := application.NewClientFromCredentials(creds)

app, _ := client.Create(ctx, &application.Application{
    Name: "my-app",
    Capabilities: &application.Capabilities{
        Messages: &application.MessagesCapability{
            Webhooks: &application.MessagesWebhooks{
                InboundURL: &application.Webhook{Address: "https://example.com/inbound", HTTPMethod: "POST"},
                StatusURL:  &application.Webhook{Address: "https://example.com/status", HTTPMethod: "POST"},
            },
        },
    },
})

apps, _ := client.List(ctx, nil)
client.Update(ctx, app.ID, app)
client.Delete(ctx, app.ID)
```

### Users API

Conversation / Voice で使うユーザーを管理します（アプリケーション JWT 認証）。

```go
import "github.com/oic0310/VonageGoSDK/pkg/vonage/users"

client, _ := users.NewClientFromCredentials(creds)

user, _ := client.Create(ctx, &users.User{Name: "alice", DisplayName: "Alice"})
all, _ := client.ListAll(ctx, nil)  // カーソルページングを自動で辿る
client.Update(ctx, user.ID, user)
client.Delete(ctx, user.ID)
```

### Subaccounts API

```go
import "github.com/oic0310/VonageGoSDK/pkg/vonage/subaccounts"

client, _ := subaccounts.NewClientFromCredentials(creds)  // プライマリアカウントの認証情報

list, _ := client.List(ctx)
sub, _ := client.Create(ctx, &subaccounts.CreateSubaccountRequest{Name: "dept-a"})

// 残高・クレジットの振替
client.TransferBalance(ctx, &subaccounts.TransferRequest{
    From: "primary-key", To: sub.APIKey, Amount: 10.0,
})

// 番号の付け替え
client.TransferNumber(ctx, &subaccounts.NumberTransferRequest{
    From: "primary-key", To: sub.APIKey, Number: "81501234567", Country: "JP",
})
```

### Redact API

GDPR 等の対応として、送受信レコードから個人情報を削除します。

```go
import "github.com/oic0310/VonageGoSDK/pkg/vonage/redact"

client, _ := redact.NewClientFromCredentials(creds)
client.RedactTransaction(ctx, messageID, redact.ProductSMS,
    &redact.TransactionOptions{Type: redact.TypeOutbound})
```

---

## 移行ガイド

既存の `VonageService` を使ったコードを SDK ベースに段階移行できます。

> **モジュールパスについて:** 本リポジトリのモジュールパスは `github.com/oic0310/VonageGoSDK` に統一されました（旧 `github.com/vonatrigger/poc`）。互換ラッパーは自己完結の `service/` パッケージに実装されており、旧 `internal/service/` は `service/` への型エイリアス（Deprecated）として残っています。

### 移行パターン

![移行パターン](https://www.plantuml.com/plantuml/proxy?src=https://raw.githubusercontent.com/oic0310/VonageGoSDK/develop/doc/diagrams/migration.puml)

`internal/service/` の V2 ラッパーが既存インターフェースを実装しているため、呼び出し側の変更は最小限です。

### Voice API の移行

```go
// Before（旧サービス）
vonageService := service.NewVonageService(cfg, secrets)
callResp, err := vonageService.CreateCall(ctx, phone, answerPath, eventPath)
ncco := vonageService.GenerateNCCO(text, inputURL)

// After（V2 ラッパー経由 — インターフェース互換）
vonageService, err := service.NewVonageServiceV2(cfg, secrets)
callResp, err := vonageService.CreateCall(ctx, phone, answerPath, eventPath) // 同じ呼び出し
ncco := vonageService.GenerateNCCO(text, inputURL)                          // 同じ呼び出し

// After（SDK 直接利用 — フル機能）
voiceClient := vonageService.VoiceClient()
ncco := voice.TalkAndInputJapanese(text, inputURL)
voiceClient.CreateCallWithNCCO(ctx, phone, ncco, eventURL)
```

### Messages API の移行

```go
// Before
smsResp, err := vonageService.SendSMS(ctx, phone, text)

// After（V2 ラッパー）
msgService, err := service.NewVonageMessagesServiceV2(cfg, secrets)
smsResp, err := msgService.SendSMS(ctx, phone, text)  // 同じシグネチャ

// After（SDK 直接利用）
msgClient := msgService.Client()
msgClient.SendWhatsApp(ctx, phone, text)  // WhatsApp にも送れる！
```

### Verify API の移行

```go
// Before
verifyResp, err := vonageService.StartVerification(ctx, phone)
checkResp, err := vonageService.CheckVerification(ctx, requestID, code)

// After（V2 ラッパー）
verifyService, err := service.NewVonageVerifyServiceV2(cfg, secrets)
verifyResp, err := verifyService.StartVerification(ctx, phone)   // 同じ
checkResp, err := verifyService.CheckVerification(ctx, reqID, code) // 同じ

// After（SDK 直接利用 — v2 マルチチャネル対応）
verifyClient := verifyService.Client()
result, err := verifyClient.StartVerification(ctx, phone, &verify.StartOptions{
    V2Channels: []verify.V2Channel{verify.V2ChannelSMS, verify.V2ChannelWhatsApp},
})
```

---

## アーキテクチャ

### VonaTrigger 統合フロー

SDK の全 API を組み合わせた VonaTrigger の謎解きイベントフローです。

![VonaTrigger統合フロー](https://www.plantuml.com/plantuml/proxy?src=https://raw.githubusercontent.com/oic0310/VonageGoSDK/develop/doc/diagrams/vonatrigger-integration.puml)

### エラーハンドリング

すべての API エラーは `*vonage.Error` として返ります（RFC 7807 problem+json をパース済み）。

```go
import (
    "errors"

    vonage "github.com/oic0310/VonageGoSDK/pkg/vonage"
)

resp, err := client.SendSMS(ctx, to, text)
if err != nil {
    // Vonage API エラーかチェック
    var apiErr *vonage.Error
    if errors.As(err, &apiErr) {
        fmt.Printf("HTTP %d: %s - %s\n", apiErr.StatusCode, apiErr.Title, apiErr.Detail)

        switch {
        case apiErr.IsUnauthorized():  // 401
        case apiErr.IsForbidden():     // 403
        case apiErr.IsNotFound():      // 404
        case apiErr.IsRateLimited():   // 429
        }
    }
    // その他のエラー（ネットワーク、JSON パース等）
    return err
}
```

パッケージ固有のエラー型もあります: レガシー SMS の `*sms.MessageError`（ステータスコード + 説明）、Numbers の `*numbers.Error`（error-code）、Number Insight の `*numberinsight.Error`（status + message）。

### 定義済みエラー

```go
vonage.ErrNotConfigured      // 認証情報が未設定
vonage.ErrPrivateKeyMissing  // 秘密鍵が未設定（JWT 認証が必要な API）
vonage.ErrSessionNotFound    // Video セッションが見つからない
vonage.ErrSessionExpired     // Video セッションの有効期限切れ
```

HTTP ステータスの判定は `*vonage.Error` のメソッド（`IsUnauthorized()` / `IsForbidden()` / `IsNotFound()` / `IsRateLimited()`）を使ってください。

---

## ダイアグラム一覧

すべてのダイアグラムは `doc/diagrams/` ディレクトリに PlantUML 形式で格納されています。

| ファイル | 種類 | 内容 |
|---------|------|------|
| [`architecture.puml`](diagrams/architecture.puml) | コンポーネント図 | パッケージ構成と依存関係 |
| [`auth-flow.puml`](diagrams/auth-flow.puml) | シーケンス図 | JWT / Basic 認証フロー |
| [`voice-call-sequence.puml`](diagrams/voice-call-sequence.puml) | シーケンス図 | AI 通話（インライン NCCO 方式） |
| [`voice-answer-url.puml`](diagrams/voice-answer-url.puml) | シーケンス図 | Answer URL 方式の発信フロー |
| [`ncco-builder.puml`](diagrams/ncco-builder.puml) | アクティビティ図 | NCCO Builder のメソッドチェーン構造 |
| [`messages-sequence.puml`](diagrams/messages-sequence.puml) | シーケンス図 | SMS / マルチチャネル送受信 |
| [`webhook-handling.puml`](diagrams/webhook-handling.puml) | アクティビティ図 | Webhook ハンドリングフロー |
| [`verify-sequence.puml`](diagrams/verify-sequence.puml) | シーケンス図 | 電話番号認証（v1 / v2） |
| [`video-session-sequence.puml`](diagrams/video-session-sequence.puml) | シーケンス図 | セッション管理と録画 |
| [`migration.puml`](diagrams/migration.puml) | コンポーネント図 | 旧サービスからの段階的移行パターン |
| [`vonatrigger-integration.puml`](diagrams/vonatrigger-integration.puml) | シーケンス図 | 全 API 統合利用（イベントフロー） |
| [`network-sequence.puml`](diagrams/network-sequence.puml) | シーケンス図 | Network API（SIM Swap CIBA / Number Verification） |

### ローカルでの描画

```bash
# PlantUML をインストール
brew install plantuml

# 全図を一括生成
plantuml doc/diagrams/*.puml -o ../images

# 個別生成（SVG）
plantuml doc/diagrams/architecture.puml -tsvg
```

### GitHub での表示

GitHub は PlantUML を直接レンダリングしません。本ドキュメントでは **方法 1（PlantUML Proxy）** を適用済みです。

**方法 1: PlantUML Proxy を利用（✅ 本ドキュメントで採用）**

画像リンクを以下の形式にすると、GitHub 上で自動描画されます：

```markdown
![図の名前](https://www.plantuml.com/plantuml/proxy?src=https://raw.githubusercontent.com/oic0310/VonageGoSDK/develop/doc/diagrams/architecture.puml)
```

> ⚠️ `.puml` ファイルを更新した場合、PlantUML Proxy のキャッシュにより反映まで数分かかることがあります。
> `&cache=no` パラメータを付与するとキャッシュを回避できます。

**方法 2: 画像を事前生成してコミット**

```bash
plantuml doc/diagrams/*.puml -o ../images -tpng
# doc/images/ に PNG が生成される → git add してコミット
```

**方法 3: GitHub Actions で自動生成**

```yaml
# .github/workflows/plantuml.yml
name: Generate PlantUML diagrams
on:
  push:
    paths:
      - 'doc/diagrams/**'
jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
      - uses: grassedge/generate-plantuml-action@v1
        with:
          path: doc/diagrams
          output: doc/images
        env:
          GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
```

---

## 全 API メソッドリファレンス

| API | メソッド | 説明 |
|-----|---------|------|
| **Video** | `CreateSession()` | セッション作成 |
| | `GenerateToken().Build()` | トークン生成（Fluent） |
| | `StartRecording()` / `StopRecording()` | 録画制御 |
| | `StartBroadcast()` / `StopBroadcast()` | ブロードキャスト |
| **Voice** | `CreateCallToPhone()` | 電話発信（Answer URL） |
| | `CreateCallWithNCCO()` | 電話発信（インライン NCCO） |
| | `NewNCCO().Talk().Done().Build()` | NCCO Builder |
| | `TalkJapanese()` / `TalkAndInputJapanese()` | ショートカット |
| | `MuteCall()` / `TalkIntoCall()` | 通話中操作 |
| | `TransferCall()` / `HangupCall()` | 通話制御 |
| **Messages** | `SendSMS()` | SMS 送信 |
| | `SendWhatsApp()` / `SendWhatsAppImage()` | WhatsApp 送信 |
| | `SendMMS()` | MMS 送信 |
| | `NewMessage().To().SMS().Text().Send()` | Fluent Builder |
| | `NewWebhookHandler().OnInbound().OnStatus()` | Webhook ハンドラ |
| | `ParseInboundMessage()` | 受信パース（新旧自動判別） |
| **Video（追加）** | `Signal()` / `SignalConnection()` | シグナリング |
| | `ForceDisconnect()` / `MuteStream()` / `MuteAll()` | モデレーション |
| | `StartArchive()` 系 / `ListStreams()` / `DialSIP()` | アーカイブ・ストリーム・SIP |
| **Verify** | `StartVerification()` | 認証開始（v1/v2 自動選択） |
| | `CheckVerification()` | コード検証 |
| | `CancelVerification()` | 認証キャンセル |
| | `StartV1()` / `StartV2()` / `NextWorkflow()` | API バージョン明示指定 |
| | `ListTemplates()` / `CreateTemplateFragment()` 等 | v2 テンプレート管理 |
| **SMS (レガシー)** | `SendSMS()` / `Send()` | 旧 SMS API 送信 |
| | `GenerateSignature()` / `VerifySignature()` | リクエスト署名 |
| **Webhooks** | `VerifyRequest()` / `VerifyJWT()` | 受信 Webhook の署名検証 |
| **Network** | `SIMSwapClient.Check()` / `RetrieveDate()` | SIM Swap 検知 |
| | `NumberVerificationClient.AuthURL()` / `ExchangeCode()` / `Verify()` | 番号検証 |
| **Account** | `GetBalance()` / `TopUp()` / `UpdateSettings()` | 残高・設定 |
| | `ListSecrets()` / `CreateSecret()` / `DeleteSecret()` | API シークレット |
| **Pricing** | `GetCountryPricing()` / `GetPrefixPricing()` / `GetFullPricing()` | 料金照会 |
| **Numbers** | `Search()` / `Buy()` / `Update()` / `Cancel()` / `List()` | 番号管理 |
| **Number Insight** | `Basic()` / `Standard()` / `Advanced()` / `AdvancedAsync()` | 番号情報 |
| **Applications** | `List()` / `Create()` / `Get()` / `Update()` / `Delete()` | アプリ CRUD |
| **Users** | `List()` / `ListAll()` / `Create()` / `Update()` / `Delete()` | ユーザー管理 |
| **Subaccounts** | `List()` / `Create()` / `Update()` | サブアカウント |
| | `TransferBalance()` / `TransferCredit()` / `TransferNumber()` | 振替 |
| **Redact** | `RedactTransaction()` | 個人情報削除 |

---

