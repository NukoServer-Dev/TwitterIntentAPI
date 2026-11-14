# TwitterIntentAPI
TwitterのIntentURLを生成するAPI

# 各URLパスの説明

## GET /tweet
```
URLパラメータ
text=ツイートするテキスト
```
ツイートを行えるURLへリダイレクトさせられます。

## GET /retweet
```
URLパラメータ
tweet_id=リツイートするポストid
```
リツイートを行えるURLへリダイレクトさせられます。

## GET /like
```
URLパラメータ
tweet_id=いいねするポストid
```
いいねを行えるURLへリダイレクトさせられます。

## GET /user
```
URLパラメータ
user_id=ユーザーのid
```
ユーザーを表示するURLへリダイレクトさせられます。

## GET /api/tweet
```
URLパラメータ
text=ツイートするテキスト
```
ツイートを行えるURLをJSONで返却します

## GET /api/retweet
```
URLパラメータ
tweet_id=リツイートするポストid
```
リツイートを行えるURLをJSONで返却します

## GET /api/like
```
URLパラメータ
tweet_id=いいねするポストid
```
いいねを行えるURLをJSONで返却します

## GET /api/user
```
URLパラメータ
user_id=ユーザーのid
```
ユーザーを表示するURLをJSONで返却します

## GET /api/ping
APIが動いているかを確認します。