package beacon

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gorilla/mux"
	"github.com/theQRL/go-qrl/common/hexutil"
	chainMock "github.com/theQRL/qrysm/beacon-chain/blockchain/testing"
	"github.com/theQRL/qrysm/beacon-chain/rpc/lookup"
	"github.com/theQRL/qrysm/beacon-chain/rpc/qrl/helpers"
	"github.com/theQRL/qrysm/beacon-chain/rpc/testutil"
	"github.com/theQRL/qrysm/beacon-chain/state"
	fieldparams "github.com/theQRL/qrysm/config/fieldparams"
	"github.com/theQRL/qrysm/config/params"
	"github.com/theQRL/qrysm/consensus-types/primitives"
	http2 "github.com/theQRL/qrysm/network/http"
	qrysmpb "github.com/theQRL/qrysm/proto/qrysm/v1alpha1"
	"github.com/theQRL/qrysm/testing/assert"
	"github.com/theQRL/qrysm/testing/require"
	"github.com/theQRL/qrysm/testing/util"
)

func TestGetValidators(t *testing.T) {
	var st state.BeaconState
	st, _ = util.DeterministicGenesisStateZond(t, 8192)

	t.Run("get all", func(t *testing.T) {
		chainService := &chainMock.ChainService{}
		s := Server{
			Stater: &testutil.MockStater{
				BeaconState: st,
			},
			HeadFetcher:           chainService,
			OptimisticModeFetcher: chainService,
			FinalizationFetcher:   chainService,
		}

		request := httptest.NewRequest(http.MethodGet, "http://example.com/qrl/v1/beacon/states/{state_id}/validators", nil)
		request = mux.SetURLVars(request, map[string]string{"state_id": "head"})
		writer := httptest.NewRecorder()
		writer.Body = &bytes.Buffer{}

		s.GetValidators(writer, request)
		assert.Equal(t, http.StatusOK, writer.Code)
		resp := &GetValidatorsResponse{}
		require.NoError(t, json.Unmarshal(writer.Body.Bytes(), resp))
		require.Equal(t, 8192, len(resp.Data))
		val := resp.Data[0]
		assert.Equal(t, "0", val.Index)
		assert.Equal(t, "40000000000000", val.Balance)
		assert.Equal(t, "active_ongoing", val.Status)
		require.NotNil(t, val.Validator)
		assert.Equal(t, "0x3d7293effc318c0d4a7e867e1364825f632a1fa1465b87ed6b73af36740107ec51a626ced3016bd65a0bff2fb3107db5a8ed4f293ec554718ccef61ea2d7e5ca367251b166c5bce9c4ad292488411da73bdb070da137d4a76ca4ebd86020495109d15ad8ecff9a3e2a1da334987f0770fc2df46f448ddb3ed357fefc3c3fafeabc1ef8c2fee81f7d904b10e7fe9dbd5bf1efd6b615f01f91c976e2b3bd18f6935a22c6a4edd7afe831660ea354464c3ca805da3f9c4179e709786b5e779ff692a0d418e9e89f5c0e6ef959b91fd958c387aee42620a97fb33d3bae84fbc066a93d7ca3cdf570fa40bceecd6b92ef4a8188cbf040eb8500857e2326b1f5ad95e103557bac73a41c6f1e49d33269ad3dfae3a7234b92fa30a5e9751ec07c6a499c1f77cebd42b87982693ceefe2eb6d38a4f8a8e6c80d93d7fe4057072fd4c988bccc7a6c94ae9f14eb99ebaf6afc371d9fa5b7c2f49f962ad41dbaf91a4acbf4447d21631fba5fdb62d5fd6fcc16071e5dbc42aaa5436477e3bebb6eb3147f90a7b235df987c55698fedcd2d103296e25bac37e2afc6ba4d4cc3045ffe81f1736d98bea2d6885e15fda2fd86e2931b2367c85f49d5301b4c4ccdc7eb2f36382c277a6f2380b2018c9c1ae9a510a963ba3b63a8c38c301cb955eef9e666999c344e533a8ca1eb492a4b872b1a92c0cfc455ab6cba71d1d4adb14a7e4b834bd7f31480686bbea878882c0c0639fd5f2fc5f58331c4c5e95fd8f908e6f05e749a92ddf61810e5a13ae24379fed5db28d56e4f20a89e7e1229b3b02ba37ef6410d2a1b095263eb7986599327985348a2962fbdb7bfbbee73cbd53938465a69bffcfcd083d2adb9df233439605b7894e661dcf2b4a58daf58c2fc8fa7e17ae4a9d918dc6f0e1ffa8301c5499e5e7231c25430e6e44052794069c41e4df3d0b1aec974644bdcfa91094c60f783ffbb7afd1399ccbcae3bc99ab5ddd48a20cf7406cafeb7349eac0f0bc9d07aaf235949f045cb6cbc11a9eddca37dca20ecd7a8324f92f86e788a73cd79ee608e578e79667a8d426f68a749c25b41b63fc534851600864a81f7f7aa0cb04a68d0424e48e07386309f7f9dcff669723f79f8e22c801075a3ecc20349391c5a59693c01c4a7cdd18cb5a05d049703f58cf9e848f1856fd33ec6134ae7b599e0bcf159c7135fa555327e54148090c5205ff462e533ebbf97249b63b02dea64b155d49dbc5ff2e78bef3ca2dcfc906c70ae220c4cf925836fcbcf683ec3196d26c63b9ba082b8a35e00e82dc0c30e9a1c56feb0d9871b1284a1a2de55477559e000e7add5b030d3949ee30aa10f4b9d789cf8a4b90135fd0101f58769440a09e768f1fc1720bb6b6edafe74a19313a36ef75311dd2baa6177a1460728b52a98befc0db03e3763ba6116013eb64cab2741191b97e8228021b934f8d34711f285f3ced603c490c1e30d88436a46bd0d11387bdf32668084b17e753820055310d57d189a6cef19c3a80c38378824cf01aeaf95634fdd2f89e5d824a40059294beabd782094e5e08ea597467de8f987dd037c569603ef776ff98d43f2bcc5dfae7be49d53a03a783f1006cbc19d013552ae4368948f78c68cab51ee11fe444df973acc360cee4f8e3fd5fa3c26c083a696e89ddeef7d62532791983cbdd468aded9c7ce4d2bb586c8564cc3a8b230d0a9d60f70683bb820a1290d41bb52044f046b9ece953b5cc2f3de4e3339c0574a6ce16a2b2565f391c8b39e79819e3175d122675c511d4814386356cf1982a8ae67118283fff7833604d1d49b6e5ae05041fc72808cc9b6cb0bb181eaed027f03d0f17f7b1afeec8cc9d0321856bcf0276035aa40d12350cfa0bf6d308e4dac845bb37d6af3a4d34fd87a5f7d76f88c5cfbcbb03787fcf0c20537146ecf9832502dd1fc9e562b70009919a067cd319c21964e47153fc03194a2247a6632c81e7e310c205d1d564f72545e10adaff36f91604e0f182603f81abacecd23bbd3670027a89afb80444b6e84245f31a2f832069674bfb52c75301e240c6d676ad3be7a4ec455bb7df738cfc6ad609c6a54890edf92d643ed895243ffe8beb7c132ad2eb9c327c6570b585d45954ad67e938444253306ff1807c8130ab3fca3087d50e7574c2570b39220a664c56643ecdfc3fad3e57725f76c1fcd5097defeb7d1b9c7e3d023d411633d7b95ff170614a06add8fd24872cfe1e0d1b27d0e42c38c21779e6bc1dc42c6bda7cc712194cb1d69b60cc96fd219aa70d6b98d11a6bb0a046851336f41761d9ecc08fb7b425886624f86aac15f2710308a826f57420d2c29d802d43e1000fa134edb8708210364319da379a5fd43f18acf090cbec75c78a7a9e569a82e3b1f04622af7c1f156e0b2a9623297a36678ae606838a51495e5f1336284a9d2edf060c81d3c31df91996fb1c8c36d328a44caa6538fe8f78fdabd63768163c089f5c34b6bdeb492844aca3956eaa63ae80e1004d7c1a21070c50291d1068a7a2b13dbf0c1988c5d1156523c1c06bf036d54c85543a272e08bf582216e092038e5f7352a2066071864b61abf6077cb79f9664bf4b8bd7a0cfd24763f0621207e939fab49caada6200c33e2756f01531616e896fe945d226ad832a67a487271a6df8eb2342496f4655adf488c641c69b71ae7735721bcf241b58b4fd874475ef45a9be44f88d0eabb9459f53fc14756e42b4d37911c37425f608ff74838baaf57c27db1af5907216e410f48a306c000ce9389994626201be9d37bbbeed3da6d599e485baab25f35adc3de1dab1745466275a48e6b495648f1a4951970b63cb6c846ca994c4bfdfa8db7b8f5dea95a5dab5565fc172c40465d5ebd761bfc8c317bd71ce9ac6b9090bd80af5ae782bb26e6e33ff404ea39dc5b593aa89da994a6804450d749a8f0678d0645ee5b2b2d5b92ca6ac5aab5294daff765f46f7c191406f26a8a178a4c1013ec206cfbce1e380d4a94a962897864c8d69c6bb13b32715f91118a5d7452667fd359de3e50ad9eb8c815d9a4a5ef5a101a6eabe7d43d446356edd061db2e88fee3439f442b3e88e661eb8c07d7a927415d928791c1c19025f0cb0c0c9aa6b06d572bcd6da5348d7ee31b84902e45e87c831a3bb2a63f8c0728f8a488ddf23b5a00735f0887e8c66d960c1b406be58c97104dd36e3eda0eaf3ece1a48cc36aa2c7586cf6b5dc2bef19adca6d5d2dcf9d1b657858381214e186ed0cceec9e05a1296a1bbb2a9747ccd7090f1ef6f4b14fb1a7a382dc1c36f6963ca87a70f9595b4b9d32e75bd7cafef1b3497bb34ef67a6fe85e3c25835a902656c573e153b8b138b06182b1a9fd99c4a9e5aa927450629feb1f4654628056c13cd99e6b26d6615571956d441a8fcbfb482446c3c1f3efc0b573caa8b0b2b6f48b72c6c00be92003717bb5a3668e24de6e5a0bced75d503bd75ab500200ff709a6ed19f0423fbebd697de614d45a51f10c29dda735cab12259d08b1ea4e42317ecc32c4634d782e7404ab90557ed5bae03d1cb8766a7366a79e2e43b0cee55348fcac48732a382b2c94f4850e8dff25d20cb4f303751d275b4f4fc84cb3e8d9df01214daa1e31293525463afac0bb105cc2ff136743d531650262db8ba5cd0f6701f3223df77bb", val.Validator.Pubkey)
		assert.Equal(t, "0xad103df0777cf3fb31cd36a074b14492a7d4a28670017df6d94da5065f856f3583bb0449c9f9d2a42aff2fe55c2bdff76bfbe62b1cd9ba88099889fd3f8f3a60", val.Validator.WithdrawalRecipient)
		assert.Equal(t, "40000000000000", val.Validator.EffectiveBalance)
		assert.Equal(t, false, val.Validator.Slashed)
		assert.Equal(t, "0", val.Validator.ActivationEligibilityEpoch)
		assert.Equal(t, "0", val.Validator.ActivationEpoch)
		assert.Equal(t, "18446744073709551615", val.Validator.ExitEpoch)
		assert.Equal(t, "18446744073709551615", val.Validator.WithdrawableEpoch)
	})
	t.Run("get by index", func(t *testing.T) {
		chainService := &chainMock.ChainService{}
		s := Server{
			Stater: &testutil.MockStater{
				BeaconState: st,
			},
			HeadFetcher:           chainService,
			OptimisticModeFetcher: chainService,
			FinalizationFetcher:   chainService,
		}

		request := httptest.NewRequest(
			http.MethodGet,
			"http://example.com/qrl/v1/beacon/states/{state_id}/validators?id=15&id=26",
			nil,
		)
		request = mux.SetURLVars(request, map[string]string{"state_id": "head"})
		writer := httptest.NewRecorder()
		writer.Body = &bytes.Buffer{}

		s.GetValidators(writer, request)
		assert.Equal(t, http.StatusOK, writer.Code)
		resp := &GetValidatorsResponse{}
		require.NoError(t, json.Unmarshal(writer.Body.Bytes(), resp))
		require.Equal(t, 2, len(resp.Data))
		assert.Equal(t, "15", resp.Data[0].Index)
		assert.Equal(t, "26", resp.Data[1].Index)
	})
	t.Run("get by pubkey", func(t *testing.T) {
		chainService := &chainMock.ChainService{}
		s := Server{
			Stater: &testutil.MockStater{
				BeaconState: st,
			},
			HeadFetcher:           chainService,
			OptimisticModeFetcher: chainService,
			FinalizationFetcher:   chainService,
		}

		pubkey1 := st.PubkeyAtIndex(primitives.ValidatorIndex(20))
		pubkey2 := st.PubkeyAtIndex(primitives.ValidatorIndex(66))
		hexPubkey1 := hexutil.Encode(pubkey1[:])
		hexPubkey2 := hexutil.Encode(pubkey2[:])
		request := httptest.NewRequest(
			http.MethodGet,
			fmt.Sprintf("http://example.com/qrl/v1/beacon/states/{state_id}/validators?id=%s&id=%s", hexPubkey1, hexPubkey2),
			nil,
		)
		request = mux.SetURLVars(request, map[string]string{"state_id": "head"})
		writer := httptest.NewRecorder()
		writer.Body = &bytes.Buffer{}

		s.GetValidators(writer, request)
		assert.Equal(t, http.StatusOK, writer.Code)
		resp := &GetValidatorsResponse{}
		require.NoError(t, json.Unmarshal(writer.Body.Bytes(), resp))
		require.Equal(t, 2, len(resp.Data))
		assert.Equal(t, "20", resp.Data[0].Index)
		assert.Equal(t, "66", resp.Data[1].Index)
	})
	t.Run("get by both index and pubkey", func(t *testing.T) {
		chainService := &chainMock.ChainService{}
		s := Server{
			Stater: &testutil.MockStater{
				BeaconState: st,
			},
			HeadFetcher:           chainService,
			OptimisticModeFetcher: chainService,
			FinalizationFetcher:   chainService,
		}

		pubkey := st.PubkeyAtIndex(primitives.ValidatorIndex(20))
		hexPubkey := hexutil.Encode(pubkey[:])
		request := httptest.NewRequest(
			http.MethodGet,
			fmt.Sprintf("http://example.com/qrl/v1/beacon/states/{state_id}/validators?id=%s&id=60", hexPubkey),
			nil,
		)
		request = mux.SetURLVars(request, map[string]string{"state_id": "head"})
		writer := httptest.NewRecorder()
		writer.Body = &bytes.Buffer{}

		s.GetValidators(writer, request)
		assert.Equal(t, http.StatusOK, writer.Code)
		resp := &GetValidatorsResponse{}
		require.NoError(t, json.Unmarshal(writer.Body.Bytes(), resp))
		require.Equal(t, 2, len(resp.Data))
		assert.Equal(t, "20", resp.Data[0].Index)
		assert.Equal(t, "60", resp.Data[1].Index)
	})
	t.Run("state ID required", func(t *testing.T) {
		s := Server{
			Stater: &testutil.MockStater{
				BeaconState: st,
			},
			HeadFetcher: &chainMock.ChainService{},
		}

		request := httptest.NewRequest(http.MethodGet, "http://example.com/qrl/v1/beacon/states/{state_id}/validators", nil)
		writer := httptest.NewRecorder()
		writer.Body = &bytes.Buffer{}

		s.GetValidator(writer, request)
		assert.Equal(t, http.StatusBadRequest, writer.Code)
		e := &http2.DefaultErrorJson{}
		require.NoError(t, json.Unmarshal(writer.Body.Bytes(), e))
		assert.Equal(t, http.StatusBadRequest, e.Code)
		assert.StringContains(t, "state_id is required in URL params", e.Message)
	})
	t.Run("unknown pubkey is ignored", func(t *testing.T) {
		chainService := &chainMock.ChainService{}
		s := Server{
			Stater: &testutil.MockStater{
				BeaconState: st,
			},
			HeadFetcher:           chainService,
			OptimisticModeFetcher: chainService,
			FinalizationFetcher:   chainService,
		}

		pubkey := st.PubkeyAtIndex(primitives.ValidatorIndex(1))
		hexPubkey := hexutil.Encode(pubkey[:])
		request := httptest.NewRequest(
			http.MethodGet,
			fmt.Sprintf("http://example.com/qrl/v1/beacon/states/{state_id}/validators?id=%s&id=%s", hexPubkey, hexutil.Encode([]byte(strings.Repeat("x", fieldparams.MLDSA87PubkeyLength)))),
			nil,
		)
		request = mux.SetURLVars(request, map[string]string{"state_id": "head"})
		writer := httptest.NewRecorder()
		writer.Body = &bytes.Buffer{}

		s.GetValidators(writer, request)
		assert.Equal(t, http.StatusOK, writer.Code)
		resp := &GetValidatorsResponse{}
		require.NoError(t, json.Unmarshal(writer.Body.Bytes(), resp))
		require.Equal(t, 1, len(resp.Data))
		assert.Equal(t, "1", resp.Data[0].Index)
	})
	t.Run("unknown index is ignored", func(t *testing.T) {
		chainService := &chainMock.ChainService{}
		s := Server{
			Stater: &testutil.MockStater{
				BeaconState: st,
			},
			HeadFetcher:           chainService,
			OptimisticModeFetcher: chainService,
			FinalizationFetcher:   chainService,
		}

		request := httptest.NewRequest(http.MethodGet, "http://example.com/qrl/v1/beacon/states/{state_id}/validators?id=1&id=99999", nil)
		request = mux.SetURLVars(request, map[string]string{"state_id": "head"})
		writer := httptest.NewRecorder()
		writer.Body = &bytes.Buffer{}

		s.GetValidators(writer, request)
		assert.Equal(t, http.StatusOK, writer.Code)
		resp := &GetValidatorsResponse{}
		require.NoError(t, json.Unmarshal(writer.Body.Bytes(), resp))
		require.Equal(t, 1, len(resp.Data))
		assert.Equal(t, "1", resp.Data[0].Index)
	})
	t.Run("execution optimistic", func(t *testing.T) {
		chainService := &chainMock.ChainService{Optimistic: true}
		s := Server{
			Stater: &testutil.MockStater{
				BeaconState: st,
			},
			HeadFetcher:           chainService,
			OptimisticModeFetcher: chainService,
			FinalizationFetcher:   chainService,
		}

		request := httptest.NewRequest(http.MethodGet, "http://example.com/qrl/v1/beacon/states/{state_id}/validators", nil)
		request = mux.SetURLVars(request, map[string]string{"state_id": "head"})
		writer := httptest.NewRecorder()
		writer.Body = &bytes.Buffer{}

		s.GetValidators(writer, request)
		assert.Equal(t, http.StatusOK, writer.Code)
		resp := &GetValidatorsResponse{}
		require.NoError(t, json.Unmarshal(writer.Body.Bytes(), resp))
		assert.Equal(t, true, resp.ExecutionOptimistic)
	})
	t.Run("finalized", func(t *testing.T) {
		headerRoot, err := helpers.BlockRootFromState(context.Background(), st)
		require.NoError(t, err)
		chainService := &chainMock.ChainService{
			FinalizedRoots: map[[64]byte]bool{
				headerRoot: true,
			},
		}
		s := Server{
			Stater: &testutil.MockStater{
				BeaconState: st,
			},
			HeadFetcher:           chainService,
			OptimisticModeFetcher: chainService,
			FinalizationFetcher:   chainService,
		}

		request := httptest.NewRequest(http.MethodGet, "http://example.com/qrl/v1/beacon/states/{state_id}/validators", nil)
		request = mux.SetURLVars(request, map[string]string{"state_id": "head"})
		writer := httptest.NewRecorder()
		writer.Body = &bytes.Buffer{}

		s.GetValidators(writer, request)
		assert.Equal(t, http.StatusOK, writer.Code)
		resp := &GetValidatorsResponse{}
		require.NoError(t, json.Unmarshal(writer.Body.Bytes(), resp))
		assert.Equal(t, true, resp.Finalized)
	})
}

func TestListValidators_FilterByStatus(t *testing.T) {
	var st state.BeaconState
	st, _ = util.DeterministicGenesisStateZond(t, 8192)

	farFutureEpoch := params.BeaconConfig().FarFutureEpoch
	validators := []*qrysmpb.Validator{
		// Pending initialized.
		{
			ActivationEpoch:            farFutureEpoch,
			ActivationEligibilityEpoch: farFutureEpoch,
		},
		// Pending queued.
		{
			ActivationEpoch:            10,
			ActivationEligibilityEpoch: 4,
		},
		// Active ongoing.
		{
			ActivationEpoch: 0,
			ExitEpoch:       farFutureEpoch,
		},
		// Active slashed.
		{
			ActivationEpoch: 0,
			ExitEpoch:       30,
			Slashed:         true,
		},
		// Active exiting.
		{
			ActivationEpoch: 3,
			ExitEpoch:       30,
			Slashed:         false,
		},
		// Exited slashed (at epoch 35).
		{
			ActivationEpoch:   3,
			ExitEpoch:         30,
			WithdrawableEpoch: 40,
			Slashed:           true,
		},
		// Exited unslashed (at epoch 35).
		{
			ActivationEpoch:   3,
			ExitEpoch:         30,
			WithdrawableEpoch: 40,
			Slashed:           false,
		},
		// Withdrawable (at epoch 45).
		{
			ActivationEpoch:   3,
			ExitEpoch:         30,
			WithdrawableEpoch: 40,
			EffectiveBalance:  params.BeaconConfig().MaxEffectiveBalance,
			Slashed:           false,
		},
		// Withdrawal done (at epoch 45).
		{
			ActivationEpoch:   3,
			ExitEpoch:         30,
			WithdrawableEpoch: 40,
			EffectiveBalance:  0,
			Slashed:           false,
		},
	}
	for _, val := range validators {
		require.NoError(t, st.AppendValidator(val))
		require.NoError(t, st.AppendBalance(params.BeaconConfig().MaxEffectiveBalance))
	}

	t.Run("active", func(t *testing.T) {
		chainService := &chainMock.ChainService{}
		s := Server{
			Stater: &lookup.BeaconDbStater{
				ChainInfoFetcher: &chainMock.ChainService{State: st},
			},
			HeadFetcher:           chainService,
			OptimisticModeFetcher: chainService,
			FinalizationFetcher:   chainService,
		}

		request := httptest.NewRequest(http.MethodGet, "http://example.com/qrl/v1/beacon/states/{state_id}/validators?status=active", nil)
		request = mux.SetURLVars(request, map[string]string{"state_id": "head"})
		writer := httptest.NewRecorder()
		writer.Body = &bytes.Buffer{}

		s.GetValidators(writer, request)
		assert.Equal(t, http.StatusOK, writer.Code)
		resp := &GetValidatorsResponse{}
		require.NoError(t, json.Unmarshal(writer.Body.Bytes(), resp))
		assert.Equal(t, 8192+2, len(resp.Data))
		for _, vc := range resp.Data {
			assert.Equal(
				t,
				true,
				vc.Status == "active_ongoing" ||
					vc.Status == "active_exiting" ||
					vc.Status == "active_slashed",
			)
		}
	})
	t.Run("active_ongoing", func(t *testing.T) {
		chainService := &chainMock.ChainService{}
		s := Server{
			Stater: &lookup.BeaconDbStater{
				ChainInfoFetcher: &chainMock.ChainService{State: st},
			},
			HeadFetcher:           chainService,
			OptimisticModeFetcher: chainService,
			FinalizationFetcher:   chainService,
		}

		request := httptest.NewRequest(http.MethodGet, "http://example.com/qrl/v1/beacon/states/{state_id}/validators?status=active_ongoing", nil)
		request = mux.SetURLVars(request, map[string]string{"state_id": "head"})
		writer := httptest.NewRecorder()
		writer.Body = &bytes.Buffer{}

		s.GetValidators(writer, request)
		assert.Equal(t, http.StatusOK, writer.Code)
		resp := &GetValidatorsResponse{}
		require.NoError(t, json.Unmarshal(writer.Body.Bytes(), resp))
		assert.Equal(t, 8192+1, len(resp.Data))
		for _, vc := range resp.Data {
			require.Equal(
				t,
				true,
				vc.Status == "active_ongoing",
			)
		}
	})
	require.NoError(t, st.SetSlot(params.BeaconConfig().SlotsPerEpoch*35))
	t.Run("exited", func(t *testing.T) {
		chainService := &chainMock.ChainService{}
		s := Server{
			Stater: &lookup.BeaconDbStater{
				ChainInfoFetcher: &chainMock.ChainService{State: st},
			},
			HeadFetcher:           chainService,
			OptimisticModeFetcher: chainService,
			FinalizationFetcher:   chainService,
		}

		request := httptest.NewRequest(http.MethodGet, "http://example.com/qrl/v1/beacon/states/{state_id}/validators?status=exited", nil)
		request = mux.SetURLVars(request, map[string]string{"state_id": "head"})
		writer := httptest.NewRecorder()
		writer.Body = &bytes.Buffer{}

		s.GetValidators(writer, request)
		assert.Equal(t, http.StatusOK, writer.Code)
		resp := &GetValidatorsResponse{}
		require.NoError(t, json.Unmarshal(writer.Body.Bytes(), resp))
		assert.Equal(t, 4, len(resp.Data))
		for _, vc := range resp.Data {
			require.Equal(
				t,
				true,
				vc.Status == "exited_unslashed" || vc.Status == "exited_slashed",
			)
		}
	})
	t.Run("pending_initialized and exited_unslashed", func(t *testing.T) {
		chainService := &chainMock.ChainService{}
		s := Server{
			Stater: &lookup.BeaconDbStater{
				ChainInfoFetcher: &chainMock.ChainService{State: st},
			},
			HeadFetcher:           chainService,
			OptimisticModeFetcher: chainService,
			FinalizationFetcher:   chainService,
		}

		request := httptest.NewRequest(
			http.MethodGet,
			"http://example.com/qrl/v1/beacon/states/{state_id}/validators?status=pending_initialized&status=exited_unslashed",
			nil,
		)
		request = mux.SetURLVars(request, map[string]string{"state_id": "head"})
		writer := httptest.NewRecorder()
		writer.Body = &bytes.Buffer{}

		s.GetValidators(writer, request)
		assert.Equal(t, http.StatusOK, writer.Code)
		resp := &GetValidatorsResponse{}
		require.NoError(t, json.Unmarshal(writer.Body.Bytes(), resp))
		assert.Equal(t, 4, len(resp.Data))
		for _, vc := range resp.Data {
			require.Equal(
				t,
				true,
				vc.Status == "pending_initialized" || vc.Status == "exited_unslashed",
			)
		}
	})
	t.Run("pending and exited_slashed", func(t *testing.T) {
		chainService := &chainMock.ChainService{}
		s := Server{
			Stater: &lookup.BeaconDbStater{
				ChainInfoFetcher: &chainMock.ChainService{State: st},
			},
			HeadFetcher:           chainService,
			OptimisticModeFetcher: chainService,
			FinalizationFetcher:   chainService,
		}

		request := httptest.NewRequest(
			http.MethodGet,
			"http://example.com/qrl/v1/beacon/states/{state_id}/validators?status=pending&status=exited_slashed",
			nil,
		)
		request = mux.SetURLVars(request, map[string]string{"state_id": "head"})
		writer := httptest.NewRecorder()
		writer.Body = &bytes.Buffer{}

		s.GetValidators(writer, request)
		assert.Equal(t, http.StatusOK, writer.Code)
		resp := &GetValidatorsResponse{}
		require.NoError(t, json.Unmarshal(writer.Body.Bytes(), resp))
		assert.Equal(t, 2, len(resp.Data))
		for _, vc := range resp.Data {
			require.Equal(
				t,
				true,
				vc.Status == "pending_initialized" || vc.Status == "exited_slashed",
			)
		}
	})
}

func TestGetValidator(t *testing.T) {
	var st state.BeaconState
	st, _ = util.DeterministicGenesisStateZond(t, 8192)

	t.Run("get by index", func(t *testing.T) {
		chainService := &chainMock.ChainService{}
		s := Server{
			Stater: &testutil.MockStater{
				BeaconState: st,
			},
			HeadFetcher:           chainService,
			OptimisticModeFetcher: chainService,
			FinalizationFetcher:   chainService,
		}

		request := httptest.NewRequest(http.MethodGet, "http://example.com/qrl/v1/beacon/states/{state_id}/validators/{validator_id}", nil)
		request = mux.SetURLVars(request, map[string]string{"state_id": "head", "validator_id": "15"})
		writer := httptest.NewRecorder()
		writer.Body = &bytes.Buffer{}

		s.GetValidator(writer, request)
		assert.Equal(t, http.StatusOK, writer.Code)
		resp := &GetValidatorResponse{}
		require.NoError(t, json.Unmarshal(writer.Body.Bytes(), resp))
		assert.Equal(t, "15", resp.Data.Index)
		assert.Equal(t, "40000000000000", resp.Data.Balance)
		assert.Equal(t, "active_ongoing", resp.Data.Status)
		require.NotNil(t, resp.Data.Validator)
		assert.Equal(t, "0xe87c7e0b9463491a43febc7e2d0bea0f5bdbe56f88c60eb013881f7bc6c39af7306dd9855f4270d65612959f421a7ce63faab9197ea3c4cb3b905c07293deb822cef9a3f2f48bacbba15821d603a2f6b6f00e27f3a375fa618a07c2097bb9cb7f9cff2877af5474d1f562c61333b9b8acabb029a65a49dee74d1278051dfa08f1ea2f77c19850f6ef6ddc268a05a02b9bcb4aeee6fb11196ea9a39a152d25bc5a4e68194f29b34bbaa1ec82438f29e4f8c3125de1f680bdb3750147f7fa1dad8569584dafd11c42f168de9c04ab55220297a4ae781011780174810c580386c8517b77a7bf4986fa15a6a9b4cff790593276f1f2019cb540d776ab964f4339f2aad33f13990f553b61ea4d90c9c85bffca3d520514ee28b3d0d86e3fc4436f9a8def5432c3dcd8eaa8c6730bc16394df8e9ab0ef8a0e70208d8a335338513df8e96cc7e6013a838f0f0d0e49ecfe53646547caff7c9d671800f22f4884cc7ba63c1db3a56c2d9aa9d52a25ef53f34bbac83a705cdbdabc6072ba9e9a6b4c3377e3ef18610c11ec2e689e8ecfe80106114135ba515a73eafc39c12be221cff6dd886fa2d94455b94a8a0dbb33ccd30a1e394d54977ffe6cd5257c80ecc5caf7713e8ddc8e4fc944147f3babf6d75aafa6378a70de94cffb8c169963e7d92f71e63f65c05ab47acd8bd85f5757cab46a27b80e0a587e36bb61a092d1c51e2a581d88e705abc69824495b854dbb1df6564542505f69f373d64fc515c4508adf7e6599ee20b0f256e82ceda4db964a815d797c8046808f6f94cb4870010d0d795a4747d48544a944177b638c5efa23ca6ebbfeb151ec3e238dc9237467d4b0e93b556b17e5ca3f24c6c5d2dbccf498d7f6396dce2c7a75c770fd7ca1e6010e313cd1f6fc200da23920f66eb770b5a2d8efb86db7eb9f9d06c3314ecad430b2acdf8c88e20825b9f0b814f08616be5acba1814897dc07c9473ea31e0fa61bdd8d7d8f78bf524a33242c1094b69ab1db352c31aed8ab89ec9620224823a068e7e1703cba68801f5b97ec8dc01890a8d0a9d1c749e3fa726e7fc04a3f3c8ec2051728e63e49a40b892d429e9b251879220317082baa9c9cae211578f97c277dfcace81e765da9a9de2360b7c619591da7b38bc88705321782d865a9a5e28bac2528aa9a82359ea7f8d761cf0dc2209cdea3e66c833b8047f19bec64714eeb85339ceef22ba125886dfa9a48f51d9dbb97c8921edf8eac4cde2ee4a1ec4a1c7262cc7a927098a5a20c64d7f7113e11744b6084f74ec10935ca274b79e40bbc9ed333baa0840e9d4a75ad9b1bc62352419cbee45b2dd7d59811971f1a609ccfae49075a1b5e2ff1df5087871291c9529f64a033bcfac53cad3cc399217728e038825f7cbb25aa0f4ae7f622c3ffd29bf94f197dd708aa80bd4d6003f50bcb36a34f096cdb8d0a5022db3d8555a594e86096f77c6c5119e1adf5a91f722501a2e35c102b54b83cead9c1a2ea1bc0f65649ac088b12271335d42c7e9e2cca53acdb1b297cabd56e8cf16b1817f0ec51364473f2a4bfa27a7fcad905d37b1dba7e6e00d6890821d9c7b628180fe77ee1d0ba22246fbbf489b961552a8a3e7dcaadb973190fa3d4fdcfae1ce9b6f11ad936d3f949c9389b369f19523be3331aa567a487ebd6f38aff328ba766c69b5271804d16cc162c516e912279940deeb42ab1d5cc7a8979d5a6b60d287fa12025832b315f3c1e8781cd605fd06122b821c99be0888e450146b2ee97bc1d0b9e5aefd2a181c45823680115bfbd5b3dcc4f16bdc010bd9d1c8889667103e7771feaa1be786cd600055a742f341c95af5a4567779cc941289e1e2e60ed260711379cb2dbb58d38c6a5b91695d3f38ac61982a91cf0149b040e7f1bbc1660b0e6f50364a5234aa3c3cc9c36ce6234da8ca36b3a83382ce0bc31da53672d7c415d5e29a51cfd8799f5b33d90838ffc2a829e65a969686db41adec18a8d2da5b0e0489b661e3ccc2d14e91a58254ffa4145404b4496585a84bc3a39f221c900f293e560bc9df9cb990ccbd664c623b866a488e28c867356085a9ae8686b001967154b2e299d81e8cb89291b3c206b2a447b45b686fd8740b21eb4a3d0d7d1b6ddd6251619d1d7931230c6a48a5306d4bb2e334dd5781b9f57a9d3bd3ee37ce687600663823771a502de415c223657651deac5fc63b1eb26834f44516a03a79b19b80fa06c8adcfd06790a3fb60591638ec22b2b9eb8ef35c7ef87a46d67211d6a714f7283f15ba407902d5ec5931700db583aa2d8c1c3aaa2ab79119911abf38a65558709a96fe4f2aded7f3bc60de6d8d4b72cd67e4f44fda3502d52f53117847eb5f72498b4d1e40fd33c613c528c89309e1220d8500df507efbc8bccff9b37dcffda7f35857e0260d61ee02fae052b44c1dc857090bc4b72affb64e8009672beada8024ad655d0298f645c03aaa62fcaaebaa0911b070b9a02c01d9a23da823107868a4cb4dab2209a179f102e5c7717d2d9cf609959687c441694a7eda02bda3a1c376f0c61ee6b1eb8120ab1ebb69a32c29adaad9beb6c65cc43f43d3b92f1c9afeb5630bc8c1a9eb7892a77aaf73d59fde5042cab3a3513fba31e80058acc4c1d17126e082fa133415821dbf9307cae0c9f9f5f970a5829fb986f1601b0a2147a2a474065f47f764be41a6f823d8f6cfc100361f2b0ad5e7592278ceb4d62e44a464d1cad00d82d852f1bd269f163989da6013c60de942a669a57de04a9419fb9e4e5ebce42305add120bdcc85f94e6df47b3e9b5dbfdd9791e43b234e331a49f0f9bf93ec54289207295763ec4c86d0ac417ee640f879f211742cc1e5073fbc929914c3845d8e7c559f121643f38869df98638dfdc702140b596f8b0e3c0396c0082d501b06b0cc9b6317cf3ee452e625e8e8397d2f1f97df945be59ec933ec5ba29dcdee953f5bc5e062fa0c3930827297edd39c9b1d4de9500b19858a43c13b584252b83f7beb2d0d08a063f97c421b5c57c43d8d56e2dd934c810af874fecab6b98a30c39317df8453dd3b294ce1e8e7ae8e0e649ac6a0f41aee557c3f19929e0ef2442b3851dc1185a32ba0bd08e4b13a44d1645f2ba73df44b4cbbe87e9bb511cea2b331afa2ef1e89804d8b7f5110ed86a2126d13f08a3869e12aa490b0f7fcbc14212b28ad1c8743d1a2dcddcd4b0675f77fefc719be8628f5375104189f62cd4b731e23d74eacb92308acffcbe68358ec1f83e74dfaa38aa82a97f3187b1b457a18f347e0e6bb1b3f7e91238e463b94f085de464ce38befc8eb3f89d906edbf03094ed96964ece54225d1cf67fd8a29d8c22824b7ea98c6b03d933d82e4e6d7b984a8be0f376b287cb29e697044e7f785da75681dec6bf5a2cec20dd8e116fe7235a3edbbcd1905c52a26ec647bf23af3f3fde5b5efeb37511c66af99aa9798d3ce6d413f662f8f58314f8d2bcf13b66e2deee171da0e35afc24df9a181c08aa4a7354368731288c4f8f00acae540594847e37768dade9ee4b1cf1a1ddfabd7b2aac9435235166c929ae5a4c95117def660e41b7d968368b17c94a0fa6c9b97273269a87d5eaddd6e2ae8c59747429def9c32394fa57975b5987c73de4e7dc4a10e09319ee81ee141f7b0096072af98054352c8", resp.Data.Validator.Pubkey)
		assert.Equal(t, "0x77c6722aaa1da6c7a3e3af2ad6355954c93f621619d1c88a15318bb58f9235013749669d6038e0e9f43231bf7becbfea07b4b0bcc4fe08d7b897f4ac894efe61", resp.Data.Validator.WithdrawalRecipient)
		assert.Equal(t, "40000000000000", resp.Data.Validator.EffectiveBalance)
		assert.Equal(t, false, resp.Data.Validator.Slashed)
		assert.Equal(t, "0", resp.Data.Validator.ActivationEligibilityEpoch)
		assert.Equal(t, "0", resp.Data.Validator.ActivationEpoch)
		assert.Equal(t, "18446744073709551615", resp.Data.Validator.ExitEpoch)
		assert.Equal(t, "18446744073709551615", resp.Data.Validator.WithdrawableEpoch)
	})
	t.Run("get by pubkey", func(t *testing.T) {
		chainService := &chainMock.ChainService{}
		s := Server{
			Stater: &testutil.MockStater{
				BeaconState: st,
			},
			HeadFetcher:           chainService,
			OptimisticModeFetcher: chainService,
			FinalizationFetcher:   chainService,
		}

		pubKey := st.PubkeyAtIndex(primitives.ValidatorIndex(20))
		hexPubkey := hexutil.Encode(pubKey[:])
		request := httptest.NewRequest(http.MethodGet, "http://example.com/qrl/v1/beacon/states/{state_id}/validators/{validator_id}", nil)
		request = mux.SetURLVars(request, map[string]string{"state_id": "head", "validator_id": hexPubkey})
		writer := httptest.NewRecorder()
		writer.Body = &bytes.Buffer{}

		s.GetValidator(writer, request)
		assert.Equal(t, http.StatusOK, writer.Code)
		resp := &GetValidatorResponse{}
		require.NoError(t, json.Unmarshal(writer.Body.Bytes(), resp))
		assert.Equal(t, "20", resp.Data.Index)
	})
	t.Run("state ID required", func(t *testing.T) {
		s := Server{
			Stater: &testutil.MockStater{
				BeaconState: st,
			},
			HeadFetcher: &chainMock.ChainService{},
		}

		request := httptest.NewRequest(http.MethodGet, "http://example.com/qrl/v1/beacon/states/{state_id}/validators/{validator_id}", nil)
		request = mux.SetURLVars(request, map[string]string{"validator_id": "1"})
		writer := httptest.NewRecorder()
		writer.Body = &bytes.Buffer{}

		s.GetValidator(writer, request)
		assert.Equal(t, http.StatusBadRequest, writer.Code)
		e := &http2.DefaultErrorJson{}
		require.NoError(t, json.Unmarshal(writer.Body.Bytes(), e))
		assert.Equal(t, http.StatusBadRequest, e.Code)
		assert.StringContains(t, "state_id is required in URL params", e.Message)
	})
	t.Run("validator ID required", func(t *testing.T) {
		s := Server{
			Stater: &testutil.MockStater{
				BeaconState: st,
			},
			HeadFetcher: &chainMock.ChainService{},
		}

		request := httptest.NewRequest(http.MethodGet, "http://example.com/qrl/v1/beacon/states/{state_id}/validators/{validator_id}", nil)
		request = mux.SetURLVars(request, map[string]string{"state_id": "head"})
		writer := httptest.NewRecorder()
		writer.Body = &bytes.Buffer{}

		s.GetValidator(writer, request)
		assert.Equal(t, http.StatusBadRequest, writer.Code)
		e := &http2.DefaultErrorJson{}
		require.NoError(t, json.Unmarshal(writer.Body.Bytes(), e))
		assert.Equal(t, http.StatusBadRequest, e.Code)
		assert.StringContains(t, "validator_id is required in URL params", e.Message)
	})
	t.Run("unknown index", func(t *testing.T) {
		s := Server{
			Stater: &testutil.MockStater{
				BeaconState: st,
			},
			HeadFetcher: &chainMock.ChainService{},
		}

		request := httptest.NewRequest(http.MethodGet, "http://example.com/qrl/v1/beacon/states/{state_id}/validators/{validator_id}", nil)
		request = mux.SetURLVars(request, map[string]string{"state_id": "head", "validator_id": "99999"})
		writer := httptest.NewRecorder()
		writer.Body = &bytes.Buffer{}

		s.GetValidator(writer, request)
		assert.Equal(t, http.StatusBadRequest, writer.Code)
		e := &http2.DefaultErrorJson{}
		require.NoError(t, json.Unmarshal(writer.Body.Bytes(), e))
		assert.Equal(t, http.StatusBadRequest, e.Code)
		assert.StringContains(t, "Invalid validator index", e.Message)
	})
	t.Run("unknown pubkey", func(t *testing.T) {
		s := Server{
			Stater: &testutil.MockStater{
				BeaconState: st,
			},
			HeadFetcher: &chainMock.ChainService{},
		}

		request := httptest.NewRequest(http.MethodGet, "http://example.com/qrl/v1/beacon/states/{state_id}/validators/{validator_id}", nil)
		request = mux.SetURLVars(request, map[string]string{"state_id": "head", "validator_id": hexutil.Encode([]byte(strings.Repeat("x", fieldparams.MLDSA87PubkeyLength)))})
		writer := httptest.NewRecorder()
		writer.Body = &bytes.Buffer{}

		s.GetValidator(writer, request)
		assert.Equal(t, http.StatusNotFound, writer.Code)
		e := &http2.DefaultErrorJson{}
		require.NoError(t, json.Unmarshal(writer.Body.Bytes(), e))
		assert.Equal(t, http.StatusNotFound, e.Code)
		assert.StringContains(t, "Unknown validator", e.Message)
	})
	t.Run("execution optimistic", func(t *testing.T) {
		chainService := &chainMock.ChainService{Optimistic: true}
		s := Server{
			Stater: &testutil.MockStater{
				BeaconState: st,
			},
			HeadFetcher:           chainService,
			OptimisticModeFetcher: chainService,
			FinalizationFetcher:   chainService,
		}

		request := httptest.NewRequest(http.MethodGet, "http://example.com/qrl/v1/beacon/states/{state_id}/validators/{validator_id}", nil)
		request = mux.SetURLVars(request, map[string]string{"state_id": "head", "validator_id": "15"})
		writer := httptest.NewRecorder()
		writer.Body = &bytes.Buffer{}

		s.GetValidator(writer, request)
		assert.Equal(t, http.StatusOK, writer.Code)
		resp := &GetValidatorResponse{}
		require.NoError(t, json.Unmarshal(writer.Body.Bytes(), resp))
		assert.Equal(t, true, resp.ExecutionOptimistic)
	})
	t.Run("finalized", func(t *testing.T) {
		headerRoot, err := helpers.BlockRootFromState(context.Background(), st)
		require.NoError(t, err)
		chainService := &chainMock.ChainService{
			FinalizedRoots: map[[64]byte]bool{
				headerRoot: true,
			},
		}
		s := Server{
			Stater: &testutil.MockStater{
				BeaconState: st,
			},
			HeadFetcher:           chainService,
			OptimisticModeFetcher: chainService,
			FinalizationFetcher:   chainService,
		}

		request := httptest.NewRequest(http.MethodGet, "http://example.com/qrl/v1/beacon/states/{state_id}/validators/{validator_id}", nil)
		request = mux.SetURLVars(request, map[string]string{"state_id": "head", "validator_id": "15"})
		writer := httptest.NewRecorder()
		writer.Body = &bytes.Buffer{}

		s.GetValidator(writer, request)
		assert.Equal(t, http.StatusOK, writer.Code)
		resp := &GetValidatorResponse{}
		require.NoError(t, json.Unmarshal(writer.Body.Bytes(), resp))
		assert.Equal(t, true, resp.Finalized)
	})
}

func TestGetValidatorBalances(t *testing.T) {
	var st state.BeaconState
	count := uint64(8192)
	st, _ = util.DeterministicGenesisStateZond(t, count)
	balances := make([]uint64, count)
	for i := range count {
		balances[i] = i
	}
	require.NoError(t, st.SetBalances(balances))

	t.Run("get all", func(t *testing.T) {
		chainService := &chainMock.ChainService{}
		s := Server{
			Stater: &testutil.MockStater{
				BeaconState: st,
			},
			HeadFetcher:           chainService,
			OptimisticModeFetcher: chainService,
			FinalizationFetcher:   chainService,
		}

		request := httptest.NewRequest(http.MethodGet, "http://example.com/qrl/v1/beacon/states/{state_id}/validator_balances", nil)
		request = mux.SetURLVars(request, map[string]string{"state_id": "head"})
		writer := httptest.NewRecorder()
		writer.Body = &bytes.Buffer{}

		s.GetValidatorBalances(writer, request)
		assert.Equal(t, http.StatusOK, writer.Code)
		resp := &GetValidatorBalancesResponse{}
		require.NoError(t, json.Unmarshal(writer.Body.Bytes(), resp))
		require.Equal(t, 8192, len(resp.Data))
		val := resp.Data[123]
		assert.Equal(t, "123", val.Index)
		assert.Equal(t, "123", val.Balance)
	})
	t.Run("get by index", func(t *testing.T) {
		chainService := &chainMock.ChainService{}
		s := Server{
			Stater: &testutil.MockStater{
				BeaconState: st,
			},
			HeadFetcher:           chainService,
			OptimisticModeFetcher: chainService,
			FinalizationFetcher:   chainService,
		}

		request := httptest.NewRequest(
			http.MethodGet,
			"http://example.com/qrl/v1/beacon/states/{state_id}/validator_balances?id=15&id=26",
			nil,
		)
		request = mux.SetURLVars(request, map[string]string{"state_id": "head"})
		writer := httptest.NewRecorder()
		writer.Body = &bytes.Buffer{}

		s.GetValidatorBalances(writer, request)
		assert.Equal(t, http.StatusOK, writer.Code)
		resp := &GetValidatorBalancesResponse{}
		require.NoError(t, json.Unmarshal(writer.Body.Bytes(), resp))
		require.Equal(t, 2, len(resp.Data))
		assert.Equal(t, "15", resp.Data[0].Index)
		assert.Equal(t, "26", resp.Data[1].Index)
	})
	t.Run("get by pubkey", func(t *testing.T) {
		chainService := &chainMock.ChainService{}
		s := Server{
			Stater: &testutil.MockStater{
				BeaconState: st,
			},
			HeadFetcher:           chainService,
			OptimisticModeFetcher: chainService,
			FinalizationFetcher:   chainService,
		}
		pubkey1 := st.PubkeyAtIndex(primitives.ValidatorIndex(20))
		pubkey2 := st.PubkeyAtIndex(primitives.ValidatorIndex(66))
		hexPubkey1 := hexutil.Encode(pubkey1[:])
		hexPubkey2 := hexutil.Encode(pubkey2[:])

		request := httptest.NewRequest(
			http.MethodGet,
			fmt.Sprintf("http://example.com/qrl/v1/beacon/states/{state_id}/validator_balances?id=%s&id=%s", hexPubkey1, hexPubkey2),
			nil,
		)
		request = mux.SetURLVars(request, map[string]string{"state_id": "head"})
		writer := httptest.NewRecorder()
		writer.Body = &bytes.Buffer{}

		s.GetValidatorBalances(writer, request)
		assert.Equal(t, http.StatusOK, writer.Code)
		resp := &GetValidatorBalancesResponse{}
		require.NoError(t, json.Unmarshal(writer.Body.Bytes(), resp))
		require.Equal(t, 2, len(resp.Data))
		assert.Equal(t, "20", resp.Data[0].Index)
		assert.Equal(t, "66", resp.Data[1].Index)
	})
	t.Run("get by both index and pubkey", func(t *testing.T) {
		chainService := &chainMock.ChainService{}
		s := Server{
			Stater: &testutil.MockStater{
				BeaconState: st,
			},
			HeadFetcher:           chainService,
			OptimisticModeFetcher: chainService,
			FinalizationFetcher:   chainService,
		}

		pubkey := st.PubkeyAtIndex(primitives.ValidatorIndex(20))
		hexPubkey := hexutil.Encode(pubkey[:])
		request := httptest.NewRequest(
			http.MethodGet,
			fmt.Sprintf("http://example.com/qrl/v1/beacon/states/{state_id}/validators?id=%s&id=60", hexPubkey),
			nil,
		)
		request = mux.SetURLVars(request, map[string]string{"state_id": "head"})
		writer := httptest.NewRecorder()
		writer.Body = &bytes.Buffer{}

		s.GetValidators(writer, request)
		assert.Equal(t, http.StatusOK, writer.Code)
		resp := &GetValidatorsResponse{}
		require.NoError(t, json.Unmarshal(writer.Body.Bytes(), resp))
		require.Equal(t, 2, len(resp.Data))
		assert.Equal(t, "20", resp.Data[0].Index)
		assert.Equal(t, "60", resp.Data[1].Index)
	})
	t.Run("unknown pubkey is ignored", func(t *testing.T) {
		chainService := &chainMock.ChainService{}
		s := Server{
			Stater: &testutil.MockStater{
				BeaconState: st,
			},
			HeadFetcher:           chainService,
			OptimisticModeFetcher: chainService,
			FinalizationFetcher:   chainService,
		}

		pubkey := st.PubkeyAtIndex(primitives.ValidatorIndex(1))
		hexPubkey := hexutil.Encode(pubkey[:])
		request := httptest.NewRequest(
			http.MethodGet,
			fmt.Sprintf("http://example.com/qrl/v1/beacon/states/{state_id}/validator_balances?id=%s&id=%s", hexPubkey, hexutil.Encode([]byte(strings.Repeat("x", fieldparams.MLDSA87PubkeyLength)))),
			nil,
		)
		request = mux.SetURLVars(request, map[string]string{"state_id": "head"})
		writer := httptest.NewRecorder()
		writer.Body = &bytes.Buffer{}

		s.GetValidatorBalances(writer, request)
		assert.Equal(t, http.StatusOK, writer.Code)
		resp := &GetValidatorBalancesResponse{}
		require.NoError(t, json.Unmarshal(writer.Body.Bytes(), resp))
		require.Equal(t, 1, len(resp.Data))
		assert.Equal(t, "1", resp.Data[0].Index)
	})
	t.Run("unknown index is ignored", func(t *testing.T) {
		chainService := &chainMock.ChainService{}
		s := Server{
			Stater: &testutil.MockStater{
				BeaconState: st,
			},
			HeadFetcher:           chainService,
			OptimisticModeFetcher: chainService,
			FinalizationFetcher:   chainService,
		}

		request := httptest.NewRequest(http.MethodGet, "http://example.com/qrl/v1/beacon/states/{state_id}/validator_balances?id=1&id=99999", nil)
		request = mux.SetURLVars(request, map[string]string{"state_id": "head"})
		writer := httptest.NewRecorder()
		writer.Body = &bytes.Buffer{}

		s.GetValidatorBalances(writer, request)
		assert.Equal(t, http.StatusOK, writer.Code)
		resp := &GetValidatorBalancesResponse{}
		require.NoError(t, json.Unmarshal(writer.Body.Bytes(), resp))
		require.Equal(t, 1, len(resp.Data))
		assert.Equal(t, "1", resp.Data[0].Index)
	})
	t.Run("state ID required", func(t *testing.T) {
		s := Server{
			Stater: &testutil.MockStater{
				BeaconState: st,
			},
			HeadFetcher: &chainMock.ChainService{},
		}

		request := httptest.NewRequest(http.MethodGet, "http://example.com/qrl/v1/beacon/states/{state_id}/validator_balances", nil)
		writer := httptest.NewRecorder()
		writer.Body = &bytes.Buffer{}

		s.GetValidator(writer, request)
		assert.Equal(t, http.StatusBadRequest, writer.Code)
		e := &http2.DefaultErrorJson{}
		require.NoError(t, json.Unmarshal(writer.Body.Bytes(), e))
		assert.Equal(t, http.StatusBadRequest, e.Code)
		assert.StringContains(t, "state_id is required in URL params", e.Message)
	})
	t.Run("execution optimistic", func(t *testing.T) {
		chainService := &chainMock.ChainService{Optimistic: true}
		s := Server{
			Stater: &testutil.MockStater{
				BeaconState: st,
			},
			HeadFetcher:           chainService,
			OptimisticModeFetcher: chainService,
			FinalizationFetcher:   chainService,
		}

		request := httptest.NewRequest(
			http.MethodGet,
			"http://example.com/qrl/v1/beacon/states/{state_id}/validator_balances?id=15",
			nil,
		)
		request = mux.SetURLVars(request, map[string]string{"state_id": "head"})
		writer := httptest.NewRecorder()
		writer.Body = &bytes.Buffer{}

		s.GetValidatorBalances(writer, request)
		assert.Equal(t, http.StatusOK, writer.Code)
		resp := &GetValidatorBalancesResponse{}
		require.NoError(t, json.Unmarshal(writer.Body.Bytes(), resp))
		assert.Equal(t, true, resp.ExecutionOptimistic)
	})
	t.Run("finalized", func(t *testing.T) {
		headerRoot, err := helpers.BlockRootFromState(context.Background(), st)
		require.NoError(t, err)
		chainService := &chainMock.ChainService{
			FinalizedRoots: map[[64]byte]bool{
				headerRoot: true,
			},
		}
		s := Server{
			Stater: &testutil.MockStater{
				BeaconState: st,
			},
			HeadFetcher:           chainService,
			OptimisticModeFetcher: chainService,
			FinalizationFetcher:   chainService,
		}

		request := httptest.NewRequest(
			http.MethodGet,
			"http://example.com/qrl/v1/beacon/states/{state_id}/validator_balances?id=15",
			nil,
		)
		request = mux.SetURLVars(request, map[string]string{"state_id": "head"})
		writer := httptest.NewRecorder()
		writer.Body = &bytes.Buffer{}

		s.GetValidatorBalances(writer, request)
		assert.Equal(t, http.StatusOK, writer.Code)
		resp := &GetValidatorBalancesResponse{}
		require.NoError(t, json.Unmarshal(writer.Body.Bytes(), resp))
		assert.Equal(t, true, resp.Finalized)
	})
}
