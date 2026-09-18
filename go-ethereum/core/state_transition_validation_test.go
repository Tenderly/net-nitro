package core

import (
	"errors"
	"math/big"
	"testing"

	"github.com/holiman/uint256"
	"github.com/tenderly/net-nitro/go-ethereum/common"
	"github.com/tenderly/net-nitro/go-ethereum/core/state"
	"github.com/tenderly/net-nitro/go-ethereum/core/tracing"
	"github.com/tenderly/net-nitro/go-ethereum/core/types"
	"github.com/tenderly/net-nitro/go-ethereum/core/vm"
	"github.com/tenderly/net-nitro/go-ethereum/params"
)

func validationTestEVM(t *testing.T, config vm.Config, balance, baseFee uint64) (*vm.EVM, *Message) {
	t.Helper()
	db, err := state.New(types.EmptyRootHash, state.NewDatabaseForTesting())
	if err != nil {
		t.Fatal(err)
	}
	from, to, coinbase := common.Address{1}, common.Address{2}, common.Address{3}
	db.SetBalance(from, uint256.NewInt(balance), tracing.BalanceChangeUnspecified)
	header := &types.Header{Number: big.NewInt(1), Difficulty: big.NewInt(1), BaseFee: new(big.Int).SetUint64(baseFee), GasLimit: 1_000_000}
	chainConfig := *params.AllEthashProtocolChanges
	evm := vm.NewEVM(NewEVMBlockContext(header, nil, &coinbase), db, &chainConfig, config)
	return evm, &Message{
		From: from, To: &to, Value: new(big.Int), GasLimit: 100_000,
		GasPrice: big.NewInt(1), GasFeeCap: big.NewInt(1), GasTipCap: big.NewInt(1),
	}
}

func TestExecutionValidationFeeChecks(t *testing.T) {
	for _, tc := range []struct {
		name    string
		config  vm.Config
		baseFee uint64
		tip     int64
		wantErr error
	}{
		{name: "default rejects low fee", baseFee: 10, tip: 1, wantErr: ErrFeeCapTooLow},
		{name: "NoBaseFee keeps nonzero fee validation", config: vm.Config{NoBaseFee: true}, baseFee: 10, tip: 1, wantErr: ErrFeeCapTooLow},
		{name: "base fee override", config: vm.Config{DisableBaseFeeCheck: true}, baseFee: 10, tip: 1},
		{name: "default rejects priority fee", tip: 2, wantErr: ErrTipAboveFeeCap},
		{name: "priority fee override", config: vm.Config{DisablePriorityFeeCheck: true}, tip: 2},
		{name: "base fee override keeps priority validation", config: vm.Config{DisableBaseFeeCheck: true}, baseFee: 10, tip: 2, wantErr: ErrTipAboveFeeCap},
		{name: "priority override keeps base fee validation", config: vm.Config{DisablePriorityFeeCheck: true}, baseFee: 10, tip: 2, wantErr: ErrFeeCapTooLow},
	} {
		t.Run(tc.name, func(t *testing.T) {
			evm, msg := validationTestEVM(t, tc.config, 1_000_000, tc.baseFee)
			msg.GasTipCap.SetInt64(tc.tip)
			result, err := ApplyMessage(evm, msg, new(GasPool).AddGas(msg.GasLimit))
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ApplyMessage error = %v, want %v", err, tc.wantErr)
			}
			if tc.wantErr == nil {
				if result.Err != nil || result.UsedGas != params.TxGas {
					t.Fatalf("execution = %+v", result)
				}
				wantTip := uint64(0)
				if tc.baseFee == 0 {
					wantTip = result.UsedGas
				}
				if got := evm.StateDB.GetBalance(evm.Context.Coinbase); !got.Eq(uint256.NewInt(wantTip)) {
					t.Fatalf("beneficiary balance = %v, want %d", got, wantTip)
				}
			}
		})
	}
}

func TestExecutionValidationSimulatedBalance(t *testing.T) {
	for _, tc := range []struct {
		name         string
		balance      uint64
		value        uint64
		disable      bool
		wantBalance  uint64
		wantGasDebit uint64
		wantErr      error
	}{
		{name: "default rejects unfunded", value: 7, wantErr: ErrInsufficientFunds},
		{name: "zero funds full refund", value: 7, disable: true, wantBalance: 79_000},
		{name: "partial funds saturate", balance: 50_000, value: 7, disable: true, wantBalance: 79_000, wantGasDebit: 50_000},
		{name: "funded transaction", balance: 200_000, value: 7, disable: true, wantBalance: 178_993, wantGasDebit: 100_000},
		{name: "zero value still refunds", disable: true, wantBalance: 79_000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var debited *big.Int
			evm, msg := validationTestEVM(t, vm.Config{
				DisableBalanceCheck: tc.disable,
				Tracer: &tracing.Hooks{CaptureArbitrumTransfer: func(_, _ *common.Address, amount *big.Int, _ bool, reason tracing.BalanceChangeReason) {
					if reason == tracing.BalanceDecreaseGasBuy {
						debited = new(big.Int).Set(amount)
					}
				}},
			}, tc.balance, 0)
			msg.Value.SetUint64(tc.value)
			result, err := ApplyMessage(evm, msg, new(GasPool).AddGas(msg.GasLimit))
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ApplyMessage error = %v, want %v", err, tc.wantErr)
			}
			if tc.wantErr != nil {
				if got := evm.StateDB.GetBalance(msg.From); !got.Eq(uint256.NewInt(tc.balance)) {
					t.Fatalf("rejected transaction changed balance: %v", got)
				}
				return
			}
			if result.Err != nil || result.UsedGas != params.TxGas {
				t.Fatalf("execution = %+v", result)
			}
			if got := evm.StateDB.GetBalance(msg.From); !got.Eq(uint256.NewInt(tc.wantBalance)) {
				t.Fatalf("sender balance = %v, want %d", got, tc.wantBalance)
			}
			if got := evm.StateDB.GetBalance(*msg.To); !got.Eq(uint256.NewInt(tc.value)) {
				t.Fatalf("recipient balance = %v, want %d", got, tc.value)
			}
			if debited == nil || debited.Cmp(new(big.Int).SetUint64(tc.wantGasDebit)) != 0 {
				t.Fatalf("traced gas debit = %v, want %d", debited, tc.wantGasDebit)
			}
		})
	}
}

func TestExecutionValidationPreservesFeeOpcodes(t *testing.T) {
	evm, msg := validationTestEVM(t, vm.Config{DisableBaseFeeCheck: true}, 1_000_000, 10)
	evm.StateDB.SetCode(*msg.To, []byte{
		byte(vm.GASPRICE), byte(vm.PUSH1), 0, byte(vm.MSTORE),
		byte(vm.BASEFEE), byte(vm.PUSH1), 32, byte(vm.MSTORE),
		byte(vm.PUSH1), 64, byte(vm.PUSH1), 0, byte(vm.RETURN),
	}, tracing.CodeChangeUnspecified)
	result, err := ApplyMessage(evm, msg, new(GasPool).AddGas(msg.GasLimit))
	if err != nil {
		t.Fatal(err)
	}
	if result.Err != nil || len(result.ReturnData) != 64 {
		t.Fatalf("execution = %+v", result)
	}
	if got := new(big.Int).SetBytes(result.ReturnData[:32]); got.Cmp(big.NewInt(1)) != 0 {
		t.Fatalf("GASPRICE = %v, want 1", got)
	}
	if got := new(big.Int).SetBytes(result.ReturnData[32:]); got.Cmp(big.NewInt(10)) != 0 {
		t.Fatalf("BASEFEE = %v, want 10", got)
	}
	if msg.GasPrice.Cmp(big.NewInt(1)) != 0 || msg.GasFeeCap.Cmp(big.NewInt(1)) != 0 || msg.GasTipCap.Cmp(big.NewInt(1)) != 0 {
		t.Fatal("fee fields changed")
	}
}

func TestExecutionValidationKeepsOtherChecks(t *testing.T) {
	for _, tc := range []struct {
		name    string
		setup   func(*vm.EVM, *Message)
		wantErr error
	}{
		{name: "fee cap width", setup: func(_ *vm.EVM, msg *Message) {
			msg.GasFeeCap.Lsh(big.NewInt(1), 256)
		}, wantErr: ErrFeeCapVeryHigh},
		{name: "priority fee width", setup: func(_ *vm.EVM, msg *Message) {
			msg.GasTipCap.Lsh(big.NewInt(1), 256)
		}, wantErr: ErrTipVeryHigh},
		{name: "maximum fee arithmetic", setup: func(_ *vm.EVM, msg *Message) {
			msg.GasFeeCap.Lsh(big.NewInt(1), 255)
		}, wantErr: ErrInsufficientFunds},
		{name: "intrinsic gas", setup: func(_ *vm.EVM, msg *Message) {
			msg.GasLimit = 20_000
		}, wantErr: ErrIntrinsicGas},
		{name: "nonce", setup: func(_ *vm.EVM, msg *Message) {
			msg.Nonce = 1
		}, wantErr: ErrNonceTooHigh},
		{name: "sender code", setup: func(evm *vm.EVM, msg *Message) {
			evm.StateDB.SetCode(msg.From, []byte{byte(vm.STOP)}, tracing.CodeChangeUnspecified)
		}, wantErr: ErrSenderNoEOA},
	} {
		t.Run(tc.name, func(t *testing.T) {
			evm, msg := validationTestEVM(t, vm.Config{
				DisableBaseFeeCheck: true, DisablePriorityFeeCheck: true, DisableBalanceCheck: true,
			}, 0, 10)
			tc.setup(evm, msg)
			_, err := ApplyMessage(evm, msg, new(GasPool).AddGas(msg.GasLimit))
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("ApplyMessage error = %v, want %v", err, tc.wantErr)
			}
		})
	}
}

func TestExecutionValidationRevertedSimulatedValue(t *testing.T) {
	evm, msg := validationTestEVM(t, vm.Config{DisableBalanceCheck: true}, 0, 0)
	msg.Value.SetInt64(7)
	evm.StateDB.SetCode(*msg.To, []byte{byte(vm.PUSH1), 0, byte(vm.PUSH1), 0, byte(vm.REVERT)}, tracing.CodeChangeUnspecified)
	result, err := ApplyMessage(evm, msg, new(GasPool).AddGas(msg.GasLimit))
	if err != nil {
		t.Fatal(err)
	}
	if !errors.Is(result.Err, vm.ErrExecutionReverted) {
		t.Fatalf("execution error = %v, want revert", result.Err)
	}
	if balance := evm.StateDB.GetBalance(msg.From); !balance.Eq(uint256.NewInt(7 + msg.GasLimit - result.UsedGas)) {
		t.Fatalf("sender balance = %v, want simulated value plus unused gas refund", balance)
	}
	if !evm.StateDB.GetBalance(*msg.To).IsZero() {
		t.Fatal("reverted call retained value transfer")
	}
}
