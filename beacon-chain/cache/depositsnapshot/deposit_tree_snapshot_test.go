package depositsnapshot

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/theQRL/qrysm/testing/require"
)

func TestDepositTreeSnapshot_CalculateRoot(t *testing.T) {
	// Reference roots use SHA3-512 for all 32 layers and the final
	// length mix-in with the deposit count encoded in a 64-byte chunk.
	tests := []struct {
		name         string
		finalized    int
		depositCount uint64
		want         [64]byte
	}{
		{
			name:         "empty",
			finalized:    0,
			depositCount: 0,
			want:         [64]byte{116, 98, 192, 136, 93, 165, 12, 44, 91, 102, 182, 88, 47, 103, 66, 84, 224, 68, 238, 51, 16, 9, 47, 30, 106, 126, 11, 135, 135, 67, 18, 11, 141, 99, 53, 224, 200, 218, 45, 41, 109, 20, 152, 67, 60, 70, 79, 14, 3, 243, 254, 45, 226, 75, 11, 241, 20, 160, 183, 99, 35, 129, 186, 38},
		},
		{
			name:         "1 Finalized",
			finalized:    1,
			depositCount: 2,
			want:         [64]byte{76, 178, 178, 160, 59, 232, 206, 182, 98, 205, 81, 40, 201, 229, 18, 255, 60, 144, 27, 79, 77, 152, 172, 196, 213, 122, 227, 41, 78, 215, 99, 9, 54, 37, 222, 122, 159, 120, 150, 169, 115, 119, 248, 154, 227, 253, 208, 88, 95, 122, 98, 23, 120, 110, 193, 251, 139, 160, 131, 84, 79, 40, 140, 177},
		},
		{
			name:         "many finalised",
			finalized:    6,
			depositCount: 20,
			want:         [64]byte{103, 165, 193, 223, 213, 224, 9, 98, 18, 106, 129, 159, 246, 186, 216, 220, 159, 37, 63, 193, 146, 189, 64, 134, 194, 75, 244, 214, 68, 42, 92, 28, 149, 223, 42, 108, 7, 128, 191, 41, 130, 118, 91, 56, 180, 139, 96, 83, 241, 155, 105, 104, 178, 76, 234, 160, 164, 67, 161, 100, 56, 252, 148, 128},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var finalized [][64]byte
			for i := 0; i < tt.finalized; i++ {
				finalized = append(finalized, hexString(t, fmt.Sprintf("%0128d", i)))
			}
			ds := &DepositTreeSnapshot{
				finalized:    finalized,
				depositCount: tt.depositCount,
			}
			root, err := ds.CalculateRoot()
			require.NoError(t, err)
			if got := root; !reflect.DeepEqual(got, tt.want) {
				require.DeepEqual(t, tt.want, got)
			}
		})
	}
}
