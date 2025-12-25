package ascii

import (
	"os"
	"reflect"
	"testing"
)

func TestNewFont(t *testing.T) {
	type args struct {
		fontName string
		file     *os.File
	}
	tests := []struct {
		name    string
		args    args
		want    *Font
		wantErr bool
	}{
		{
			name:    "input file is nil",
			args:    args{fontName: "assets/standard.txt", file: nil},
			want:    nil,
			wantErr: true,
		},
		{
			name:    "input font name is nil",
			args:    args{fontName: "", file: nil},
			want:    nil,
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NewFont(tt.args.fontName, tt.args.file)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewFont() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("NewFont() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFont_GetChar(t *testing.T) {
	type fields struct {
		fontName string
		body     [][]string
	}
	type args struct {
		r rune
	}
	tests := []struct {
		name   string
		fields fields
		args   args
		want   []string
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := Font{
				fontName: tt.fields.fontName,
				body:     tt.fields.body,
			}
			if got := f.GetChar(tt.args.r); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Font.GetChar() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestFont_Print(t *testing.T) {
	type fields struct {
		fontName string
		body     [][]string
	}
	type args struct {
		text string
	}
	tests := []struct {
		name    string
		fields  fields
		args    args
		wantErr bool
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f := Font{
				fontName: tt.fields.fontName,
				body:     tt.fields.body,
			}
			if err := f.Print(tt.args.text); (err != nil) != tt.wantErr {
				t.Errorf("Font.Print() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestSplitByNewline(t *testing.T) {
	type args struct {
		s string
	}
	tests := []struct {
		name string
		args args
		want []string
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := SplitByNewline(tt.args.s); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("SplitByNewline() = %v, want %v", got, tt.want)
			}
		})
	}
}
