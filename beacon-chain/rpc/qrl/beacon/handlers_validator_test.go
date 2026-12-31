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
		assert.Equal(t, "0x794ff3bcec07b6141ff76352457e9152b8409bacc646a55a7facd2539eb0704d46b778d2438df4ce06037762d0946ec56dfe8d6ac35605700eeae2c6b15d88b5e1512b01d68388a80a727f8aa90cfc092edd431e05ca5d01c5321983b5c3f287a69095de95411bf518fb05d28e351053ea8c5355d86a535919f411010a305f6a9e01db489f990d59b1a13f424858f55086f019c4ae4d11ff4845dfb3671420e645b87bc3d327a0f3b05bb62ed7e84317560760e2f01e8433dc75b2a4270fc79b2e9d066fecfae3f500ab4173efd9beaf907df6995ca5b7eee09e9d986b7cc536eea214531d6ca2511aba758cb848bb8751f25bef143b650e903fc376334b9d42c53da3052267f4925d6fdc7d6aabeb4b2eb5dde262aa0b1a7028d5046d13b5597d7f21c9e13f3c4d6a93f84d2eacd305403e498b62985908cc95a107c5fdd70532941b163b0cc08d87db541559a0e481fec05320c003b3177ce6db96e699459a2383ab941ae5f70931588bc036543b0c7b000ec3af3b74d94c4c2819cea811ffd1d337db12b1d7e44a7f8758c82ead9ed0560fd486524bcc978bdaeeafc442ad4979e8d995bed6e73e28e934bb3e1616e8cea3235ec2a04ce3e0ce22292162e036072ba88a3814b1087029e8c11ed7b94d202330ad0b960dfa6aa960f2e27651fed02f78b9c563d39fd2bb10bacd5f7aff29ddce175d566d52e438d69547538f720c4024ebbbf7b81b2ff06c92933b374f46f49eb6b5a6061f0126231f8bbdb5081746153e228a91932283887de4830fb07de280b4bcdc32ae1744996741b4595f7484a0ef4e5184bd3e84f903793b394cc21415359d229020faaedd6065b5dc8c98e22383fc491eb22213931d4999c363203b8c12171bcd33b05faced0fdd872edef2dcfdf88d7065d5e83873adceab76456382327b205afd00f4963f3b3cc8f6d3e36624242b564659117dcbdf1580c490a1a85aa6c124afca4ee762cc956b68312c55c918bdce8073fdaadd1a8fcc3193f199aeb76a141e0387671ca5883983bee67b1f9c2cfc21f9fc71b92168317c9219ae22a193e83a8e45aeb4f64f6abda57a9d055e19f604eed98a9650922ce9546d2d32a72d8237369f924673e83be835f856ac3b4b2b27340ebe56342e265dd34d09c2e51445a557de077f76fd83e903a6679cc712ff29b9e074c1def55803368528edbec818ceb0febcb8dd4a76510b1a91ba9541d406989b15f8c9aa277deeb6244bee6ed091d9c7570d537ef416ebb693ebdaf40846f2b54db45121974d56215e4fe63a43c78633d6e4c76724f7d3b6604570f93b8c04c51fcf1e2ecc1eaa7d7bc7910e47a23bd76c299eb2b6e4c9cd2bd69a4de3daf09e851c56471e0fe0de0dc2dfb6923a1e290f2a65b19c5efe0965d209136e0657694b2fd111909c7b67e30bc934e763ec30dab8b80a3c5e8dbf97b6b6f556c0214d81a7ea5c340710f50fcc87ae11eb9207165507ded403ab434079f90fc95c021cbcdf3aa372c5742ea8f61028d2636921ce9d0c5f0aee644c18044243da5dbb3ae93f1134b53f7123b3beda955b0e0b0afa7593fa8f1ad5c5e81486f2c706503a9c34de33a4a18077a39e780b9f5da0337887cc3c6b97ebe6c7f7253d4483b02aebe695cd8b8d5e99c3e846d6692c90b8bfc961c8b9d6dab0826bbdbf652503413e20ce9f7f91cbe4219130af0e5417e727492f613cc9f83f3aa9cbdf6a7d5130bb54c41915fc4d864e10ca686507552dec2d70038a1a4fa1fc9e639fcbd618b4f6b2921915e7b287b1d280768b40a851c16e8152f4858359d221dd69200193d8eb36163ed4f3fa4f92b2434c01e8ea77a464ef0075801bf5c411119e9ea92685bc3ac0bf9ea5753fc754772451c97f66dd3f826c8f3dc5aa369deb39db5ba5bc419e7846d9c2713e4d0a20729438bdbcf2c68ac9dd0614acd8458597593eb98a64c7f1c614e2e3622f0ad860c742d2f3f6e08a8f5440e24cb1a21ee2476e7f804ad7580a54a4dbda7a6d825d04346332e64acddb9eb537a941447055961895bfc255d205fba5ad212624ec97992ea48fd5536d69c759a3638a605f16cf73fa3bbf4cc5f84e2504532cc316d779e059c07554318e0d8d25dfbaee0abb544ce3a075101789d44ddb0a9e03b9f4ba0051007109af6d4f0a19eed613dc7b1efc8afcaf9fcc6e693c70d49dc8b20f5454877e9de6b21cf84e4b2afeabab08757402489ee0adf586ab04a64f6a445720c84fff017a5ba248a3f1a3e969f83eb4dc08527717e2348e8ea5f79919368cae7930577ae78ed38f9e923b0810cb8b808a0b803f0efb1e0e2ebf5b440b81822cd922734f2eb6aa6e2162a16e22283edee8df7b48021cfd9ad8d0a2129345f7428af46023dc0e93b7532896f2c3d34b2ce903a0ea3448c3557a44c81af50553ca2a0f71f35dae45933c6545604535b26a6c0f38d703478df87f13a9eeaefd3dc87d533def7dbcb8f14478b4535f16cd3ff788001d877ea163851f5bef6aacfbe2b892862cdebf60880f301485d9546db87fdd3ab2996c8c634071e58a902dadade0baf0c92fce97c4f7d050e1f471ee503c84211da10e0bba38d5488c53bfd3b0c0bd6b18e8f8b7569a83eab76bcf5fa480a74037ea4f8b29a7f77bd96a000f8ffda74953cbaa0736e15535f4cab48a9562560346ef7db3ccf54becac0524db50b77862197d62f4a13f8df7398c53f2d9f159c3d8bb5341847f016c22022ecc9b8c2c2a00c69a491c99ab2617bc4c9ad34665dab64762efaadc3e0e4c6af6693e11899951b403559292644c90fb71b6f4f258688972cb58895de206565a66f3bd5569ffde5ffa58c915262f8053616d14f3a2dea80c5c9a074caaa896a8dc0f1d2bfa12792737dc8d24e4e6d2ac1c567bb98f885433b7ab46938a5985b316a3eb7faaf77d2d5725b9be10b1cef36ebb430b91d8d4e937195a43f80419e485e54710414787c6ffb5ad4b79100112d811a5f918b23496cab199bbd3682506c04f95c330d4c10ee35098e0f0fcc9acc7c800f2f0fffcf8ffc5a82986f5a4735d47020a711e7191c49f91293172533846db7553c41fcf7f423a598c125163671d6ef29d2deb54d0f72d6379195355a44ef5ab339adb18851200af4b89b74cc7afd5119fcc7edd5f74ed57a10b09e9321e27d9481a0d4343872d86f082ec54b58002aa0c9ac611467bdac76c6d1bc11e13ebd3f0b3a1a8e9172ffe4d8ec19eba8b51d4a410f32a5f5c3fc8b159bedca84ee4f4642ae6cd5fe9843d0b7835b0a713fb1f235ddcd5d037beb189d84d834d1550268597d3ac66e8db6bbb620868875760491fb24636d9747c12ea0b8cd544e64196cbbe0054e9b17bb78aa846ded93b322ee9d0dd5865344b4de6549ced98285be80761cdee2e04a90e027239032bedf4c033f8b7bd70ded2b262984db4493c6561e2792617da4595615a10c6a92321c4501c3fcc49a23aeecfd49da6956785d976338e8b8c49e568b38ca5228161530e0430a07841377b8abfcb7769d9a30da60ced12a6d5903c2e0f064bb7dcc93819d31244cb0981d86a8caa8f31ed6d891ef0f1495a3dab3c03491faf63df9c191475900b2b3c38a9820dad84ce7aa08e2abe41c002cbdae28f74ca4e3c0da88d888ed2b95cd224bc1b45", val.Validator.Pubkey)
		assert.Equal(t, "0xca2f3628e486a1865754dc6c09b7362f2888ea8ff22a3381256fa14c6fd8c806007e91cf095790f2afb4c22e90c3085ccdac086c40957b12aa82d65d426dd899", val.Validator.WithdrawalRecipient)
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
		assert.Equal(t, "0x193d3d7686ffa550961466ea0390d7e08c57522627ea5683828f2604b366d61d11d297e4042146290942ab532e38d597eb048f4ca49893f36aa6aa37c71a14f7b90e031662e3d7763da7228023ff023700ef344d9ff2dd499de8bbc7e7ef75fecd6bcf1e8763a34a8b8ae1608e30f9d3202925dc44c4cbab83f43638556b4f0d5acde49e5c42c6b0f36880d4482c9aca6088e4e36477623ce408b9d6ead39b09675b350400a87bedee042e21bcd2291cd6900fe30ff8030089a1558f3f089d109cb8f1e5bcf966de0f975cd091be6c3fef4168369188f7293251fe4f0ce3052f59982c02992b6da69f274aa4036adf5f96c1681cfda41dfbaee43c5917fa7a767277a71d369db8632bcfa260f18abb90b87589fe6ee383aad172966b64f765d7a3131860e89844e1810fa623f47f7f389d12c8d73f59388bc56f1d04485f3e3096c29f1ba0ef1f978f5603b8ee4965c6284f7797d44d165a27fde8512cacc79cab3a95c62a231fcb4254e2e7d95784e9cf9e52223eae405145da390168e1c5b51ff19082b4a12aec4fe2547691d994e00ecf061955304266410aa9b5ddbeae50ca407b06990a2935a2f7147a0da6c8f6e11c8b3712e5a143ecd4afe097a2f5d8f50833adeddbc78804ae604f3bded2e9e618e8efbf2d0f3372362c1dd85d67e97e2d5776ef0a851d06b2d897dfd9ee2249f7c19e88d5f7f90fc085b250ea8b1527d1b8ac521dbceb4c7ac2f75a2307f21c00db22b0aa4ea231f44208233cd07daca9a37c51f01fbed85f8a81e65938387de4598be581560ae31ed7f8c2a8899ece390c43be6f18b9f23246d2b124d8ae669ceee13c58ff7109cc0be5a10d9c60336f3a9c8bb88e85c044247087be0f01e2a3acd052bd07608d7a62b0a72c8b146451c7c39f0274fb5b76244e5a0b5ee6dfb075c6b1444ffe637de2636f9f558ffdb05c99fa9949b004ed64d96b609188a1a1566f3294d9b107e80caed6c4b77a160c22e02e2058fb42f8cdd7a6462427439d8f427231ca874ad18d8d63623e06d12eb552f063b0ce2758c680856b8e35bf83aed9e41b46ddcd77961dfd38ad738457144be2dde4f85005e17dc7cabd03486ac457ed3c74bcb7fe777bbbee135dcf88091655fbba6e2a53fa7d1eed5b111499fb3d81e5c3b55afadb39a32c735f30c607c340ec98817909aa9883c9c2ce78c0a9f1a1ee597ed7c792025fa8a2ea530b2adb15523af2b7cc5b6bf1bed237860406fa1b1574156eb555d2365df66ad07bb70bbe037c12365ffa13dd77ca6f3873535bbda8097455c95225a14bdb5b7b1d1007a49ce8f25dc787ab022563c1861345d45dfd008cb32280a0b9f4c23abf9b7686dbce0a75de077182f027309cc6cb6392d2cbb762d59f59f3b48c7969e59263cafb71fb22ccb471e380a572d585c5eb91e07d46585f51612b5fdd80b7be3a73ca2977c7a9a207c598a4025911a7acf62018090f806878163665a1daab4f0362aa6169a48b7a8eac3c877adbd2a835640355dbc1e7ee1b0fec6fb911b830eb8fbac17e0f09deea140a1192ee905c585011a2cdb751d911210cb1c73277d75ebf568e917d339dba7e2e840dfe329552ffb91f0933e52e3b81a7b1ada0ac6ef40a8327f89f0e700ff20cf69d8aaf03340d7a79765fb8797140f38e224890c74904ea99a263c3b73c496467f1c91268b032b2cc177cb30033213b63da13142f6bbb40c3e27826fabceb6df0eef35f2bad1b1d5611e0a8237480d487a8e5f807eebb492bb88ec9bda875a1b5ebe0a24c979382b298b014f051c5514444af27401775efe0de9c5d10ca0b05fd1d2f552bb646b5dc57038520832f1cd876579091d98e480d3ca505c56ab3b55e782964084a7075e9b961b9de8680fcfaeac02bb1351cb457eeb5e46f98e9be30cb60a87ab568535dce0ed1a09e935190bf31dd94e22ae409ba63f6ba6992498691f97cc1b802df4d1268b06993149c337ea4a2978968e5a701fbe899c5fd974ef9d9b8ccd42e8287847c910189b2999862a8d558096b3b100c0747a9944a3a26f183c64b3d6670018bc8ebe8d53c3464f65c1d2f198c8638be3ee8249cf0f732a06cd288dc95fd6b19aadd612f8bde4e0ebf6ba531071b47ad517fcea8f4a74eab937d2c9e629f2f008aa1b0931620eae421432662204c44477eb0d666dd85ee60de2ab1b490100cb65f771d4b19e746404670203985372b815760a8c7419c711592261ef68892824cb708ed323d4a899f17309708fca3f8474ea9526c12a57988cac52e5e32fbcf7020306912bc929c1c32448785ad5229b605070d1e75acb07794efcd96d344ed0dd30845a3aba5a32233e58b7366055c5d7234e4db7db7ef43a2e1a8904c5f33307d74d207f0adc7e55f4ff64c9eee35109e07cd55bbef72468ec5f376c7d5aa1f966c678c84ef3c9858c2e783917fc738cb6969afea04a9e9b5b4b2cc34fb26c9971078dc2558247a1d750799fb7fede2606e2ea42f4fd42f028a155adb9604c8f0245cfcf2457092fc2324ef138bf685f9aa2b727d6b9204202fa7b14ec302c005873324725bef40bb7c91300a06e2e0d9531e1ca8f50f5faa80f07669ae3897201b9c29ac1e5c624af83d5e32d7b97c4c8dae7ab1dd8894f880d21593adef58c715e1dbf4f2afcb8e3e97c1e2a08c837630906e183fc89043fdf15d7f1f713c605c1af8904e57049c1842c6ad2411f1eb5d2ac023c65ef11a18de0c01a50448ee94230ac98ceff72a326e18a81a8829ffef2dce003caeb61830127422c2cc3fa99cbef9e4ee6f2b047eef2eea1e8c1e1565f55410b4d6fcac8aa977865ef11efb5dad9b93a8153c5a44910b9e60cbb5993d8d31e9c7b3fd858c4f0b9bf193e7a9c3260a3574dbc54af65243c3e8fa6aac6ffd8d4209a9c3a690c2606861c1f584e81c16723cf0dee62c21eb2603a32a0d2aca25745543f28a59c00a7e8f68e7255f143ed95432482238444ccb4cb5a765648575d93adbe1a86412e1783f6422db2e187a5419568725f0bd6c3434ee16d2b8bef5a368849a0eda2f86afd90178a8b110bc3e46fc4e098175a08e1a6dd0653d60449a66127c35537296373b2457ba09036cda4119dc72b1a7110605bf82199615f4ec9f383d489eda01871e5cbef4d34023cf0f3b1219980dd6022d3b59871cac2b6fe4d50ca6cf9177085e0e819173cc62ac3f7fecec8938558005f5778a2eb8cacc1e4b0f7acfa1e29bd04f7475feeff66e6e7102b51a8426a34efabfc7d747f7c7744a2c65ab437caf1931a25130a0174018fd4717b5b211b551c55a65d16d87d08dad8278002f14ee41c6b43802b1ab82f7f74f71d888f1d56f336f4cb621ef6bb1ce0e0d2ba9457fe7ae736154479d4211188e763c1f5a1c80d5809b508b4b4cf6cc2c6fd53ed11ad5ee5fdb97e58dae49c96548aaadd7b16260990546d2ae2757dc4ccde7f1fda43a249aac68b462b731160b914e131ab3877a05ff19efa4ace2fb53b3528fb3237cba412bfffaa2a5484f98adcba44353033829fa5154668fadc67f9af282e07307b3dcaea711bb2606fc7b343211866b7fe0f4025a45e99d36600a8aa0cbe57cae930635e1590aee9197e70b259769cf82cae3c46e68e6346f8d93115a59e6c4eb09e56612d7d7ce662ac0ab67", resp.Data.Validator.Pubkey)
		assert.Equal(t, "0xad316abe0d14dfb17098d0bf610d9cc96d61fbe67ba33f6b3fa707b6a461aba95993e04ad4c502c3e1ddd4ae1820e15ab6bdd23f2991c651a2284c5b6139ccd4", resp.Data.Validator.WithdrawalRecipient)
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
