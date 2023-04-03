package handlers

import (
	"assignment2/structs"
	"reflect"
	"testing"
)

func TestGetRecordsBetweenDates(t *testing.T) {

	case1 := []structs.CountryInfo{{Name: "Norway", Code: "nor", Year: 1970, Renewable: float64(0.3)},
		{Name: "Norway", Code: "nor", Year: 1971, Renewable: float64(0.3)},
		{Name: "Norway", Code: "nor", Year: 1972, Renewable: float64(0.3)},
		{Name: "Norway", Code: "nor", Year: 1973, Renewable: float64(0.3)},
		{Name: "Norway", Code: "nor", Year: 1974, Renewable: float64(0.3)},
		{Name: "Norway", Code: "nor", Year: 1975, Renewable: float64(0.3)},
	}
	result1 := []structs.CountryInfo{
		{Name: "Norway", Code: "nor", Year: 1972, Renewable: float64(0.3)},
		{Name: "Norway", Code: "nor", Year: 1973, Renewable: float64(0.3)},
		{Name: "Norway", Code: "nor", Year: 1974, Renewable: float64(0.3)},
	}

	type args struct {
		records *[]structs.CountryInfo
		begin   int
		end     int
	}
	tests := []struct {
		name string
		args args
		want []structs.CountryInfo
	}{
		{
			name: "Testing defaults",
			args: args{
				records: &case1,
				begin:   BEGINING_DEFAULT,
				end:     END_DEFAULT,
			},
			want: case1,
		},
		{
			name: "Testing with limits",
			args: args{
				records: &case1,
				begin:   1972,
				end:     1974,
			},
			want: result1,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := GetRecordsBetweenDates(test.args.records, test.args.begin, test.args.end); !reflect.DeepEqual(got, test.want) {
				t.Errorf("GetRecordsBetweenDates() = %v, want %v", got, test.want)
			}
		})
	}
}
