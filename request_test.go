package alice

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/AlekSi/shoulda"
	"github.com/AlekSi/shoulda/musta"
)

func TestRequestDecode(t *testing.T) {
	// from https://tech.yandex.ru/dialogs/alice/doc/protocol-docpage/#request
	b := []byte(`
	{
		"meta": {
			"locale": "ru-RU",
			"timezone": "Europe/Moscow",
			"client_id": "ru.yandex.searchplugin/5.80 (Samsung Galaxy; Android 4.4)",
			"interfaces": {
				"screen": {}
			}
		},
		"request": {
			"command": "закажи пиццу на улицу льва толстого, 16 на завтра",
			"original_utterance": "закажи пиццу на улицу льва толстого, 16 на завтра",
			"type": "SimpleUtterance",
			"markup": {
				"dangerous_context": true
			},
			"payload": {},
			"nlu": {
				"tokens": [
					"закажи",
					"пиццу",
					"на",
					"льва",
					"толстого",
					"16",
					"на",
					"завтра"
				],
				"entities": [
					{
						"tokens": {
							"start": 2,
							"end": 6
						},
						"type": "YANDEX.GEO",
						"value": {
							"house_number": "16",
							"street": "льва толстого"
						}
					},
					{
						"tokens": {
							"start": 3,
							"end": 5
						},
						"type": "YANDEX.FIO",
						"value": {
							"first_name": "лев",
							"last_name": "толстой"
						}
					},
					{
						"tokens": {
							"start": 5,
							"end": 6
						},
						"type": "YANDEX.NUMBER",
						"value": 16
					},
					{
						"tokens": {
							"start": 6,
							"end": 8
						},
						"type": "YANDEX.DATETIME",
						"value": {
							"day": 1,
							"day_is_relative": true
						}
					}
				]
			}
		},
		"session": {
			"new": true,
			"message_id": 4,
			"session_id": "2eac4854-fce721f3-b845abba-20d60",
			"skill_id": "3ad36498-f5rd-4079-a14b-788652932056",
			"user_id": "AC9WC3DF6FCE052E45A4566A48E6B7193774B84814CE49A922E163B8B29881DC"
		},
		"version": "1.0"
	}`)

	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	var req Request
	musta.NoError(t, d.Decode(&req))
	shoulda.BeTrue(t, req.Meta.HasScreen())
	expectedTokens := []string{"закажи", "пиццу", "на", "льва", "толстого", "16", "на", "завтра"}
	shoulda.BeDeepEqual(t, req.Request.NLU.Tokens, expectedTokens)
	musta.BeEqual(t, len(req.Request.NLU.Entities), 4)

	geo := req.Request.NLU.Entities[0]
	shoulda.BeEqual(t, geo.Tokens.Start, 2)
	shoulda.BeEqual(t, geo.Tokens.End, 6)
	shoulda.BeEqual(t, geo.Type, EntityYandexGeo)
	shoulda.BeDeepEqual(t, geo.YandexGeo(), &YandexGeo{Street: "льва толстого", HouseNumber: "16"})

	fio := req.Request.NLU.Entities[1]
	shoulda.BeEqual(t, fio.Tokens.Start, 3)
	shoulda.BeEqual(t, fio.Tokens.End, 5)
	shoulda.BeEqual(t, fio.Type, EntityYandexFio)
	shoulda.BeDeepEqual(t, fio.YandexFio(), &YandexFio{FirstName: "лев", LastName: "толстой"})

	num := req.Request.NLU.Entities[2]
	shoulda.BeEqual(t, num.Tokens.Start, 5)
	shoulda.BeEqual(t, num.Tokens.End, 6)
	shoulda.BeEqual(t, num.Type, EntityYandexNumber)
	shoulda.BeEqual(t, num.YandexNumber().String(), "16")

	dt := req.Request.NLU.Entities[3]
	shoulda.BeEqual(t, dt.Tokens.Start, 6)
	shoulda.BeEqual(t, dt.Tokens.End, 8)
	shoulda.BeEqual(t, dt.Type, EntityYandexDateTime)
	shoulda.BeDeepEqual(t, dt.YandexDateTime(), &YandexDateTime{Day: 1, DayIsRelative: true})
}
