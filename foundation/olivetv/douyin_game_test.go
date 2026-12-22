package olivetv

import "testing"

func TestIsDouyinGame(t *testing.T) {
	tests := []struct {
		name string
		data string
		want bool
	}{
		{
			name: "game room",
			data: `{"game_data":{"game_tag_info":{"is_game":1,"game_tag_name":"和平精英"}}}`,
			want: true,
		},
		{
			name: "non game room",
			data: `{"game_data":{"game_tag_info":{"is_game":0}}}`,
			want: false,
		},
		{
			name: "missing game data",
			data: `{"title":"聊天"}`,
			want: false,
		},
		{
			name: "thirdgame stream url fallback",
			data: `{"stream_url":{"flv_pull_url":{"FULL_HD1":"http://pull-flv.douyincdn.com/thirdgame/stream-or4.flv"}}}`,
			want: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isDouyinGame(tt.data); got != tt.want {
				t.Fatalf("isDouyinGame() = %v, want %v", got, tt.want)
			}
		})
	}
}
