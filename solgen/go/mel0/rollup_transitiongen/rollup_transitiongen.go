// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package rollup_transitiongen

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"time"

	ethereum "github.com/tenderly/net-nitro/go-ethereum"
	"github.com/tenderly/net-nitro/go-ethereum/accounts/abi"
	"github.com/tenderly/net-nitro/go-ethereum/accounts/abi/bind"
	"github.com/tenderly/net-nitro/go-ethereum/common"
	"github.com/tenderly/net-nitro/go-ethereum/core/types"
	"github.com/tenderly/net-nitro/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
	_ = time.Tick
	_ = context.Background
)

// AssertionInputs is an auto generated low-level Go binding around an user-defined struct.
type AssertionInputs struct {
	BeforeStateData BeforeStateData
	BeforeState     AssertionState
	AfterState      AssertionState
}

// AssertionNode is an auto generated low-level Go binding around an user-defined struct.
type AssertionNode struct {
	FirstChildBlock  uint64
	SecondChildBlock uint64
	CreatedAtBlock   uint64
	IsFirstChild     bool
	Status           uint8
	ConfigHash       [32]byte
}

// AssertionState is an auto generated low-level Go binding around an user-defined struct.
type AssertionState struct {
	GlobalState    GlobalState
	MachineStatus  uint8
	EndHistoryRoot [32]byte
}

// BeforeStateData is an auto generated low-level Go binding around an user-defined struct.
type BeforeStateData struct {
	PrevPrevAssertionHash [32]byte
	SequencerBatchAcc     [32]byte
	ConfigData            ConfigData
}

// BufferConfig is an auto generated low-level Go binding around an user-defined struct.
type BufferConfig struct {
	Threshold            uint64
	Max                  uint64
	ReplenishRateInBasis uint64
}

// Config is an auto generated low-level Go binding around an user-defined struct.
type Config struct {
	ConfirmPeriodBlocks            uint64
	StakeToken                     common.Address
	BaseStake                      *big.Int
	WasmModuleRoot                 [32]byte
	Owner                          common.Address
	LoserStakeEscrow               common.Address
	ChainId                        *big.Int
	ChainConfig                    string
	MinimumAssertionPeriod         *big.Int
	ValidatorAfkBlocks             uint64
	MiniStakeValues                []*big.Int
	SequencerInboxMaxTimeVariation ISequencerInboxMaxTimeVariation
	LayerZeroBlockEdgeHeight       *big.Int
	LayerZeroBigStepEdgeHeight     *big.Int
	LayerZeroSmallStepEdgeHeight   *big.Int
	GenesisAssertionState          AssertionState
	AnyTrustFastConfirmer          common.Address
	NumBigStepLevel                uint8
	ChallengeGracePeriodBlocks     uint64
	BufferConfig                   BufferConfig
	DataCostEstimate               *big.Int
}

// ConfigData is an auto generated low-level Go binding around an user-defined struct.
type ConfigData struct {
	WasmModuleRoot             [32]byte
	RequiredStake              *big.Int
	ChallengeManager           common.Address
	ConfirmPeriodBlocks        uint64
	TargetParentChainBlockHash [32]byte
}

// ContractDependencies is an auto generated low-level Go binding around an user-defined struct.
type ContractDependencies struct {
	Bridge                 common.Address
	SequencerInbox         common.Address
	Inbox                  common.Address
	Outbox                 common.Address
	RollupEventInbox       common.Address
	ChallengeManager       common.Address
	RollupAdminLogic       common.Address
	RollupUserLogic        common.Address
	ValidatorWalletCreator common.Address
	MelConfig              common.Address
}

// GlobalState is an auto generated low-level Go binding around an user-defined struct.
type GlobalState struct {
	Bytes32Vals [2][32]byte
	U64Vals     [2]uint64
}

// IRollupCoreStaker is an auto generated low-level Go binding around an user-defined struct.
type IRollupCoreStaker struct {
	AmountStaked          *big.Int
	LatestStakedAssertion [32]byte
	Index                 uint64
	IsStaked              bool
	WithdrawalAddress     common.Address
}

// ISequencerInboxMaxTimeVariation is an auto generated low-level Go binding around an user-defined struct.
type ISequencerInboxMaxTimeVariation struct {
	DelayBlocks   *big.Int
	FutureBlocks  *big.Int
	DelaySeconds  *big.Int
	FutureSeconds *big.Int
}

// LegacyAssertionInputs is an auto generated low-level Go binding around an user-defined struct.
type LegacyAssertionInputs struct {
	BeforeStateData LegacyBeforeStateData
	BeforeState     AssertionState
	AfterState      AssertionState
}

// LegacyBeforeStateData is an auto generated low-level Go binding around an user-defined struct.
type LegacyBeforeStateData struct {
	PrevPrevAssertionHash [32]byte
	SequencerBatchAcc     [32]byte
	ConfigData            LegacyConfigData
}

// LegacyConfigData is an auto generated low-level Go binding around an user-defined struct.
type LegacyConfigData struct {
	WasmModuleRoot      [32]byte
	RequiredStake       *big.Int
	ChallengeManager    common.Address
	ConfirmPeriodBlocks uint64
	NextInboxPosition   uint64
}

// IAssertionChainTransitionMetaData contains all meta data concerning the IAssertionChainTransition contract.
var IAssertionChainTransitionMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"nextInboxPosition\",\"type\":\"uint64\"}],\"internalType\":\"structLegacyConfigData\",\"name\":\"configData\",\"type\":\"tuple\"}],\"name\":\"validateConfig\",\"outputs\":[],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// IAssertionChainTransitionABI is the input ABI used to generate the binding from.
// Deprecated: Use IAssertionChainTransitionMetaData.ABI instead.
var IAssertionChainTransitionABI = IAssertionChainTransitionMetaData.ABI

// IAssertionChainTransition is an auto generated Go binding around an Ethereum contract.
type IAssertionChainTransition struct {
	IAssertionChainTransitionCaller     // Read-only binding to the contract
	IAssertionChainTransitionTransactor // Write-only binding to the contract
	IAssertionChainTransitionFilterer   // Log filterer for contract events
}

// IAssertionChainTransitionCaller is an auto generated read-only Go binding around an Ethereum contract.
type IAssertionChainTransitionCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IAssertionChainTransitionTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IAssertionChainTransitionTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IAssertionChainTransitionFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IAssertionChainTransitionFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IAssertionChainTransitionSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IAssertionChainTransitionSession struct {
	Contract     *IAssertionChainTransition // Generic contract binding to set the session for
	CallOpts     bind.CallOpts              // Call options to use throughout this session
	TransactOpts bind.TransactOpts          // Transaction auth options to use throughout this session
}

// IAssertionChainTransitionCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IAssertionChainTransitionCallerSession struct {
	Contract *IAssertionChainTransitionCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                    // Call options to use throughout this session
}

// IAssertionChainTransitionTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IAssertionChainTransitionTransactorSession struct {
	Contract     *IAssertionChainTransitionTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                    // Transaction auth options to use throughout this session
}

// IAssertionChainTransitionRaw is an auto generated low-level Go binding around an Ethereum contract.
type IAssertionChainTransitionRaw struct {
	Contract *IAssertionChainTransition // Generic contract binding to access the raw methods on
}

// IAssertionChainTransitionCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IAssertionChainTransitionCallerRaw struct {
	Contract *IAssertionChainTransitionCaller // Generic read-only contract binding to access the raw methods on
}

// IAssertionChainTransitionTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IAssertionChainTransitionTransactorRaw struct {
	Contract *IAssertionChainTransitionTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIAssertionChainTransition creates a new instance of IAssertionChainTransition, bound to a specific deployed contract.
func NewIAssertionChainTransition(address common.Address, backend bind.ContractBackend) (*IAssertionChainTransition, error) {
	contract, err := bindIAssertionChainTransition(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IAssertionChainTransition{IAssertionChainTransitionCaller: IAssertionChainTransitionCaller{contract: contract}, IAssertionChainTransitionTransactor: IAssertionChainTransitionTransactor{contract: contract}, IAssertionChainTransitionFilterer: IAssertionChainTransitionFilterer{contract: contract}}, nil
}

// NewIAssertionChainTransitionCaller creates a new read-only instance of IAssertionChainTransition, bound to a specific deployed contract.
func NewIAssertionChainTransitionCaller(address common.Address, caller bind.ContractCaller) (*IAssertionChainTransitionCaller, error) {
	contract, err := bindIAssertionChainTransition(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IAssertionChainTransitionCaller{contract: contract}, nil
}

// NewIAssertionChainTransitionTransactor creates a new write-only instance of IAssertionChainTransition, bound to a specific deployed contract.
func NewIAssertionChainTransitionTransactor(address common.Address, transactor bind.ContractTransactor) (*IAssertionChainTransitionTransactor, error) {
	contract, err := bindIAssertionChainTransition(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IAssertionChainTransitionTransactor{contract: contract}, nil
}

// NewIAssertionChainTransitionFilterer creates a new log filterer instance of IAssertionChainTransition, bound to a specific deployed contract.
func NewIAssertionChainTransitionFilterer(address common.Address, filterer bind.ContractFilterer) (*IAssertionChainTransitionFilterer, error) {
	contract, err := bindIAssertionChainTransition(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IAssertionChainTransitionFilterer{contract: contract}, nil
}

// bindIAssertionChainTransition binds a generic wrapper to an already deployed contract.
func bindIAssertionChainTransition(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IAssertionChainTransitionMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IAssertionChainTransition *IAssertionChainTransitionRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IAssertionChainTransition.Contract.IAssertionChainTransitionCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IAssertionChainTransition *IAssertionChainTransitionRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IAssertionChainTransition.Contract.IAssertionChainTransitionTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IAssertionChainTransition *IAssertionChainTransitionRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IAssertionChainTransition.Contract.IAssertionChainTransitionTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IAssertionChainTransition *IAssertionChainTransitionCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IAssertionChainTransition.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IAssertionChainTransition *IAssertionChainTransitionTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IAssertionChainTransition.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IAssertionChainTransition *IAssertionChainTransitionTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IAssertionChainTransition.Contract.contract.Transact(opts, method, params...)
}

// ValidateConfig is a free data retrieval call binding the contract method 0x04972af9.
//
// Solidity: function validateConfig(bytes32 assertionHash, (bytes32,uint256,address,uint64,uint64) configData) view returns()
func (_IAssertionChainTransition *IAssertionChainTransitionCaller) ValidateConfig(opts *bind.CallOpts, assertionHash [32]byte, configData LegacyConfigData) error {
	var out []interface{}
	err := _IAssertionChainTransition.contract.Call(opts, &out, "validateConfig", assertionHash, configData)

	if err != nil {
		return err
	}

	return err

}

// ValidateConfig is a free data retrieval call binding the contract method 0x04972af9.
//
// Solidity: function validateConfig(bytes32 assertionHash, (bytes32,uint256,address,uint64,uint64) configData) view returns()
func (_IAssertionChainTransition *IAssertionChainTransitionSession) ValidateConfig(assertionHash [32]byte, configData LegacyConfigData) error {
	return _IAssertionChainTransition.Contract.ValidateConfig(&_IAssertionChainTransition.CallOpts, assertionHash, configData)
}

// ValidateConfig is a free data retrieval call binding the contract method 0x04972af9.
//
// Solidity: function validateConfig(bytes32 assertionHash, (bytes32,uint256,address,uint64,uint64) configData) view returns()
func (_IAssertionChainTransition *IAssertionChainTransitionCallerSession) ValidateConfig(assertionHash [32]byte, configData LegacyConfigData) error {
	return _IAssertionChainTransition.Contract.ValidateConfig(&_IAssertionChainTransition.CallOpts, assertionHash, configData)
}

// IRollupAdminTransitionMetaData contains all meta data concerning the IRollupAdminTransition contract.
var IRollupAdminTransitionMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"prevAssertionHash\",\"type\":\"bytes32\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"prevPrevAssertionHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"sequencerBatchAcc\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"nextInboxPosition\",\"type\":\"uint64\"}],\"internalType\":\"structLegacyConfigData\",\"name\":\"configData\",\"type\":\"tuple\"}],\"internalType\":\"structLegacyBeforeStateData\",\"name\":\"beforeStateData\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"beforeState\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"afterState\",\"type\":\"tuple\"}],\"internalType\":\"structLegacyAssertionInputs\",\"name\":\"assertion\",\"type\":\"tuple\"},{\"internalType\":\"bytes32\",\"name\":\"expectedAssertionHash\",\"type\":\"bytes32\"}],\"name\":\"forceCreateAssertion\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// IRollupAdminTransitionABI is the input ABI used to generate the binding from.
// Deprecated: Use IRollupAdminTransitionMetaData.ABI instead.
var IRollupAdminTransitionABI = IRollupAdminTransitionMetaData.ABI

// IRollupAdminTransition is an auto generated Go binding around an Ethereum contract.
type IRollupAdminTransition struct {
	IRollupAdminTransitionCaller     // Read-only binding to the contract
	IRollupAdminTransitionTransactor // Write-only binding to the contract
	IRollupAdminTransitionFilterer   // Log filterer for contract events
}

// IRollupAdminTransitionCaller is an auto generated read-only Go binding around an Ethereum contract.
type IRollupAdminTransitionCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IRollupAdminTransitionTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IRollupAdminTransitionTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IRollupAdminTransitionFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IRollupAdminTransitionFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IRollupAdminTransitionSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IRollupAdminTransitionSession struct {
	Contract     *IRollupAdminTransition // Generic contract binding to set the session for
	CallOpts     bind.CallOpts           // Call options to use throughout this session
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// IRollupAdminTransitionCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IRollupAdminTransitionCallerSession struct {
	Contract *IRollupAdminTransitionCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                 // Call options to use throughout this session
}

// IRollupAdminTransitionTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IRollupAdminTransitionTransactorSession struct {
	Contract     *IRollupAdminTransitionTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                 // Transaction auth options to use throughout this session
}

// IRollupAdminTransitionRaw is an auto generated low-level Go binding around an Ethereum contract.
type IRollupAdminTransitionRaw struct {
	Contract *IRollupAdminTransition // Generic contract binding to access the raw methods on
}

// IRollupAdminTransitionCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IRollupAdminTransitionCallerRaw struct {
	Contract *IRollupAdminTransitionCaller // Generic read-only contract binding to access the raw methods on
}

// IRollupAdminTransitionTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IRollupAdminTransitionTransactorRaw struct {
	Contract *IRollupAdminTransitionTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIRollupAdminTransition creates a new instance of IRollupAdminTransition, bound to a specific deployed contract.
func NewIRollupAdminTransition(address common.Address, backend bind.ContractBackend) (*IRollupAdminTransition, error) {
	contract, err := bindIRollupAdminTransition(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IRollupAdminTransition{IRollupAdminTransitionCaller: IRollupAdminTransitionCaller{contract: contract}, IRollupAdminTransitionTransactor: IRollupAdminTransitionTransactor{contract: contract}, IRollupAdminTransitionFilterer: IRollupAdminTransitionFilterer{contract: contract}}, nil
}

// NewIRollupAdminTransitionCaller creates a new read-only instance of IRollupAdminTransition, bound to a specific deployed contract.
func NewIRollupAdminTransitionCaller(address common.Address, caller bind.ContractCaller) (*IRollupAdminTransitionCaller, error) {
	contract, err := bindIRollupAdminTransition(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IRollupAdminTransitionCaller{contract: contract}, nil
}

// NewIRollupAdminTransitionTransactor creates a new write-only instance of IRollupAdminTransition, bound to a specific deployed contract.
func NewIRollupAdminTransitionTransactor(address common.Address, transactor bind.ContractTransactor) (*IRollupAdminTransitionTransactor, error) {
	contract, err := bindIRollupAdminTransition(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IRollupAdminTransitionTransactor{contract: contract}, nil
}

// NewIRollupAdminTransitionFilterer creates a new log filterer instance of IRollupAdminTransition, bound to a specific deployed contract.
func NewIRollupAdminTransitionFilterer(address common.Address, filterer bind.ContractFilterer) (*IRollupAdminTransitionFilterer, error) {
	contract, err := bindIRollupAdminTransition(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IRollupAdminTransitionFilterer{contract: contract}, nil
}

// bindIRollupAdminTransition binds a generic wrapper to an already deployed contract.
func bindIRollupAdminTransition(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IRollupAdminTransitionMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IRollupAdminTransition *IRollupAdminTransitionRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IRollupAdminTransition.Contract.IRollupAdminTransitionCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IRollupAdminTransition *IRollupAdminTransitionRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IRollupAdminTransition.Contract.IRollupAdminTransitionTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IRollupAdminTransition *IRollupAdminTransitionRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IRollupAdminTransition.Contract.IRollupAdminTransitionTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IRollupAdminTransition *IRollupAdminTransitionCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IRollupAdminTransition.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IRollupAdminTransition *IRollupAdminTransitionTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IRollupAdminTransition.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IRollupAdminTransition *IRollupAdminTransitionTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IRollupAdminTransition.Contract.contract.Transact(opts, method, params...)
}

// ForceCreateAssertion is a paid mutator transaction binding the contract method 0x9a7b4556.
//
// Solidity: function forceCreateAssertion(bytes32 prevAssertionHash, ((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_IRollupAdminTransition *IRollupAdminTransitionTransactor) ForceCreateAssertion(opts *bind.TransactOpts, prevAssertionHash [32]byte, assertion LegacyAssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _IRollupAdminTransition.contract.Transact(opts, "forceCreateAssertion", prevAssertionHash, assertion, expectedAssertionHash)
}

// ForceCreateAssertion is a paid mutator transaction binding the contract method 0x9a7b4556.
//
// Solidity: function forceCreateAssertion(bytes32 prevAssertionHash, ((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_IRollupAdminTransition *IRollupAdminTransitionSession) ForceCreateAssertion(prevAssertionHash [32]byte, assertion LegacyAssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _IRollupAdminTransition.Contract.ForceCreateAssertion(&_IRollupAdminTransition.TransactOpts, prevAssertionHash, assertion, expectedAssertionHash)
}

// ForceCreateAssertion is a paid mutator transaction binding the contract method 0x9a7b4556.
//
// Solidity: function forceCreateAssertion(bytes32 prevAssertionHash, ((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_IRollupAdminTransition *IRollupAdminTransitionTransactorSession) ForceCreateAssertion(prevAssertionHash [32]byte, assertion LegacyAssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _IRollupAdminTransition.Contract.ForceCreateAssertion(&_IRollupAdminTransition.TransactOpts, prevAssertionHash, assertion, expectedAssertionHash)
}

// IRollupCoreTransitionMetaData contains all meta data concerning the IRollupCoreTransition contract.
var IRollupCoreTransitionMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"parentAssertionHash\",\"type\":\"bytes32\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"prevPrevAssertionHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"sequencerBatchAcc\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"nextInboxPosition\",\"type\":\"uint64\"}],\"internalType\":\"structLegacyConfigData\",\"name\":\"configData\",\"type\":\"tuple\"}],\"internalType\":\"structLegacyBeforeStateData\",\"name\":\"beforeStateData\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"beforeState\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"afterState\",\"type\":\"tuple\"}],\"indexed\":false,\"internalType\":\"structLegacyAssertionInputs\",\"name\":\"assertion\",\"type\":\"tuple\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"afterInboxBatchAcc\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"targetParentChainBlockHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"}],\"name\":\"AssertionCreated\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"nextInboxPosition\",\"type\":\"uint64\"}],\"internalType\":\"structLegacyConfigData\",\"name\":\"configData\",\"type\":\"tuple\"}],\"name\":\"validateConfig\",\"outputs\":[],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// IRollupCoreTransitionABI is the input ABI used to generate the binding from.
// Deprecated: Use IRollupCoreTransitionMetaData.ABI instead.
var IRollupCoreTransitionABI = IRollupCoreTransitionMetaData.ABI

// IRollupCoreTransition is an auto generated Go binding around an Ethereum contract.
type IRollupCoreTransition struct {
	IRollupCoreTransitionCaller     // Read-only binding to the contract
	IRollupCoreTransitionTransactor // Write-only binding to the contract
	IRollupCoreTransitionFilterer   // Log filterer for contract events
}

// IRollupCoreTransitionCaller is an auto generated read-only Go binding around an Ethereum contract.
type IRollupCoreTransitionCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IRollupCoreTransitionTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IRollupCoreTransitionTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IRollupCoreTransitionFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IRollupCoreTransitionFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IRollupCoreTransitionSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IRollupCoreTransitionSession struct {
	Contract     *IRollupCoreTransition // Generic contract binding to set the session for
	CallOpts     bind.CallOpts          // Call options to use throughout this session
	TransactOpts bind.TransactOpts      // Transaction auth options to use throughout this session
}

// IRollupCoreTransitionCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IRollupCoreTransitionCallerSession struct {
	Contract *IRollupCoreTransitionCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                // Call options to use throughout this session
}

// IRollupCoreTransitionTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IRollupCoreTransitionTransactorSession struct {
	Contract     *IRollupCoreTransitionTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                // Transaction auth options to use throughout this session
}

// IRollupCoreTransitionRaw is an auto generated low-level Go binding around an Ethereum contract.
type IRollupCoreTransitionRaw struct {
	Contract *IRollupCoreTransition // Generic contract binding to access the raw methods on
}

// IRollupCoreTransitionCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IRollupCoreTransitionCallerRaw struct {
	Contract *IRollupCoreTransitionCaller // Generic read-only contract binding to access the raw methods on
}

// IRollupCoreTransitionTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IRollupCoreTransitionTransactorRaw struct {
	Contract *IRollupCoreTransitionTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIRollupCoreTransition creates a new instance of IRollupCoreTransition, bound to a specific deployed contract.
func NewIRollupCoreTransition(address common.Address, backend bind.ContractBackend) (*IRollupCoreTransition, error) {
	contract, err := bindIRollupCoreTransition(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IRollupCoreTransition{IRollupCoreTransitionCaller: IRollupCoreTransitionCaller{contract: contract}, IRollupCoreTransitionTransactor: IRollupCoreTransitionTransactor{contract: contract}, IRollupCoreTransitionFilterer: IRollupCoreTransitionFilterer{contract: contract}}, nil
}

// NewIRollupCoreTransitionCaller creates a new read-only instance of IRollupCoreTransition, bound to a specific deployed contract.
func NewIRollupCoreTransitionCaller(address common.Address, caller bind.ContractCaller) (*IRollupCoreTransitionCaller, error) {
	contract, err := bindIRollupCoreTransition(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IRollupCoreTransitionCaller{contract: contract}, nil
}

// NewIRollupCoreTransitionTransactor creates a new write-only instance of IRollupCoreTransition, bound to a specific deployed contract.
func NewIRollupCoreTransitionTransactor(address common.Address, transactor bind.ContractTransactor) (*IRollupCoreTransitionTransactor, error) {
	contract, err := bindIRollupCoreTransition(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IRollupCoreTransitionTransactor{contract: contract}, nil
}

// NewIRollupCoreTransitionFilterer creates a new log filterer instance of IRollupCoreTransition, bound to a specific deployed contract.
func NewIRollupCoreTransitionFilterer(address common.Address, filterer bind.ContractFilterer) (*IRollupCoreTransitionFilterer, error) {
	contract, err := bindIRollupCoreTransition(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IRollupCoreTransitionFilterer{contract: contract}, nil
}

// bindIRollupCoreTransition binds a generic wrapper to an already deployed contract.
func bindIRollupCoreTransition(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IRollupCoreTransitionMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IRollupCoreTransition *IRollupCoreTransitionRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IRollupCoreTransition.Contract.IRollupCoreTransitionCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IRollupCoreTransition *IRollupCoreTransitionRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IRollupCoreTransition.Contract.IRollupCoreTransitionTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IRollupCoreTransition *IRollupCoreTransitionRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IRollupCoreTransition.Contract.IRollupCoreTransitionTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IRollupCoreTransition *IRollupCoreTransitionCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IRollupCoreTransition.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IRollupCoreTransition *IRollupCoreTransitionTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IRollupCoreTransition.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IRollupCoreTransition *IRollupCoreTransitionTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IRollupCoreTransition.Contract.contract.Transact(opts, method, params...)
}

// ValidateConfig is a free data retrieval call binding the contract method 0x04972af9.
//
// Solidity: function validateConfig(bytes32 assertionHash, (bytes32,uint256,address,uint64,uint64) configData) view returns()
func (_IRollupCoreTransition *IRollupCoreTransitionCaller) ValidateConfig(opts *bind.CallOpts, assertionHash [32]byte, configData LegacyConfigData) error {
	var out []interface{}
	err := _IRollupCoreTransition.contract.Call(opts, &out, "validateConfig", assertionHash, configData)

	if err != nil {
		return err
	}

	return err

}

// ValidateConfig is a free data retrieval call binding the contract method 0x04972af9.
//
// Solidity: function validateConfig(bytes32 assertionHash, (bytes32,uint256,address,uint64,uint64) configData) view returns()
func (_IRollupCoreTransition *IRollupCoreTransitionSession) ValidateConfig(assertionHash [32]byte, configData LegacyConfigData) error {
	return _IRollupCoreTransition.Contract.ValidateConfig(&_IRollupCoreTransition.CallOpts, assertionHash, configData)
}

// ValidateConfig is a free data retrieval call binding the contract method 0x04972af9.
//
// Solidity: function validateConfig(bytes32 assertionHash, (bytes32,uint256,address,uint64,uint64) configData) view returns()
func (_IRollupCoreTransition *IRollupCoreTransitionCallerSession) ValidateConfig(assertionHash [32]byte, configData LegacyConfigData) error {
	return _IRollupCoreTransition.Contract.ValidateConfig(&_IRollupCoreTransition.CallOpts, assertionHash, configData)
}

// IRollupCoreTransitionAssertionCreatedIterator is returned from FilterAssertionCreated and is used to iterate over the raw logs and unpacked data for AssertionCreated events raised by the IRollupCoreTransition contract.
type IRollupCoreTransitionAssertionCreatedIterator struct {
	Event *IRollupCoreTransitionAssertionCreated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *IRollupCoreTransitionAssertionCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IRollupCoreTransitionAssertionCreated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(IRollupCoreTransitionAssertionCreated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *IRollupCoreTransitionAssertionCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IRollupCoreTransitionAssertionCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IRollupCoreTransitionAssertionCreated represents a AssertionCreated event raised by the IRollupCoreTransition contract.
type IRollupCoreTransitionAssertionCreated struct {
	AssertionHash              [32]byte
	ParentAssertionHash        [32]byte
	Assertion                  LegacyAssertionInputs
	AfterInboxBatchAcc         [32]byte
	TargetParentChainBlockHash [32]byte
	WasmModuleRoot             [32]byte
	RequiredStake              *big.Int
	ChallengeManager           common.Address
	ConfirmPeriodBlocks        uint64
	Raw                        types.Log // Blockchain specific contextual infos
}

// FilterAssertionCreated is a free log retrieval operation binding the contract event 0xb59d3830618879267e8336eefb56e7a24ea84e444d5472721e556ee7ec6729ec.
//
// Solidity: event AssertionCreated(bytes32 indexed assertionHash, bytes32 indexed parentAssertionHash, ((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 afterInboxBatchAcc, bytes32 targetParentChainBlockHash, bytes32 wasmModuleRoot, uint256 requiredStake, address challengeManager, uint64 confirmPeriodBlocks)
func (_IRollupCoreTransition *IRollupCoreTransitionFilterer) FilterAssertionCreated(opts *bind.FilterOpts, assertionHash [][32]byte, parentAssertionHash [][32]byte) (*IRollupCoreTransitionAssertionCreatedIterator, error) {

	var assertionHashRule []interface{}
	for _, assertionHashItem := range assertionHash {
		assertionHashRule = append(assertionHashRule, assertionHashItem)
	}
	var parentAssertionHashRule []interface{}
	for _, parentAssertionHashItem := range parentAssertionHash {
		parentAssertionHashRule = append(parentAssertionHashRule, parentAssertionHashItem)
	}

	logs, sub, err := _IRollupCoreTransition.contract.FilterLogs(opts, "AssertionCreated", assertionHashRule, parentAssertionHashRule)
	if err != nil {
		return nil, err
	}
	return &IRollupCoreTransitionAssertionCreatedIterator{contract: _IRollupCoreTransition.contract, event: "AssertionCreated", logs: logs, sub: sub}, nil
}

// WatchAssertionCreated is a free log subscription operation binding the contract event 0xb59d3830618879267e8336eefb56e7a24ea84e444d5472721e556ee7ec6729ec.
//
// Solidity: event AssertionCreated(bytes32 indexed assertionHash, bytes32 indexed parentAssertionHash, ((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 afterInboxBatchAcc, bytes32 targetParentChainBlockHash, bytes32 wasmModuleRoot, uint256 requiredStake, address challengeManager, uint64 confirmPeriodBlocks)
func (_IRollupCoreTransition *IRollupCoreTransitionFilterer) WatchAssertionCreated(opts *bind.WatchOpts, sink chan<- *IRollupCoreTransitionAssertionCreated, assertionHash [][32]byte, parentAssertionHash [][32]byte) (event.Subscription, error) {

	var assertionHashRule []interface{}
	for _, assertionHashItem := range assertionHash {
		assertionHashRule = append(assertionHashRule, assertionHashItem)
	}
	var parentAssertionHashRule []interface{}
	for _, parentAssertionHashItem := range parentAssertionHash {
		parentAssertionHashRule = append(parentAssertionHashRule, parentAssertionHashItem)
	}

	logs, sub, err := _IRollupCoreTransition.contract.WatchLogs(opts, "AssertionCreated", assertionHashRule, parentAssertionHashRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IRollupCoreTransitionAssertionCreated)
				if err := _IRollupCoreTransition.contract.UnpackLog(event, "AssertionCreated", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseAssertionCreated is a log parse operation binding the contract event 0xb59d3830618879267e8336eefb56e7a24ea84e444d5472721e556ee7ec6729ec.
//
// Solidity: event AssertionCreated(bytes32 indexed assertionHash, bytes32 indexed parentAssertionHash, ((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 afterInboxBatchAcc, bytes32 targetParentChainBlockHash, bytes32 wasmModuleRoot, uint256 requiredStake, address challengeManager, uint64 confirmPeriodBlocks)
func (_IRollupCoreTransition *IRollupCoreTransitionFilterer) ParseAssertionCreated(log types.Log) (*IRollupCoreTransitionAssertionCreated, error) {
	event := new(IRollupCoreTransitionAssertionCreated)
	if err := _IRollupCoreTransition.contract.UnpackLog(event, "AssertionCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IRollupUserTransitionMetaData contains all meta data concerning the IRollupUserTransition contract.
var IRollupUserTransitionMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"parentAssertionHash\",\"type\":\"bytes32\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"prevPrevAssertionHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"sequencerBatchAcc\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"nextInboxPosition\",\"type\":\"uint64\"}],\"internalType\":\"structLegacyConfigData\",\"name\":\"configData\",\"type\":\"tuple\"}],\"internalType\":\"structLegacyBeforeStateData\",\"name\":\"beforeStateData\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"beforeState\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"afterState\",\"type\":\"tuple\"}],\"indexed\":false,\"internalType\":\"structLegacyAssertionInputs\",\"name\":\"assertion\",\"type\":\"tuple\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"afterInboxBatchAcc\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"targetParentChainBlockHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"}],\"name\":\"AssertionCreated\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"prevAssertionHash\",\"type\":\"bytes32\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"confirmState\",\"type\":\"tuple\"},{\"internalType\":\"bytes32\",\"name\":\"winningEdgeId\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"nextInboxPosition\",\"type\":\"uint64\"}],\"internalType\":\"structLegacyConfigData\",\"name\":\"prevConfig\",\"type\":\"tuple\"},{\"internalType\":\"bytes32\",\"name\":\"inboxAcc\",\"type\":\"bytes32\"}],\"name\":\"confirmAssertion\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"prevPrevAssertionHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"sequencerBatchAcc\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"nextInboxPosition\",\"type\":\"uint64\"}],\"internalType\":\"structLegacyConfigData\",\"name\":\"configData\",\"type\":\"tuple\"}],\"internalType\":\"structLegacyBeforeStateData\",\"name\":\"beforeStateData\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"beforeState\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"afterState\",\"type\":\"tuple\"}],\"internalType\":\"structLegacyAssertionInputs\",\"name\":\"assertion\",\"type\":\"tuple\"},{\"internalType\":\"bytes32\",\"name\":\"expectedAssertionHash\",\"type\":\"bytes32\"}],\"name\":\"fastConfirmNewAssertion\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenAmount\",\"type\":\"uint256\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"prevPrevAssertionHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"sequencerBatchAcc\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"nextInboxPosition\",\"type\":\"uint64\"}],\"internalType\":\"structLegacyConfigData\",\"name\":\"configData\",\"type\":\"tuple\"}],\"internalType\":\"structLegacyBeforeStateData\",\"name\":\"beforeStateData\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"beforeState\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"afterState\",\"type\":\"tuple\"}],\"internalType\":\"structLegacyAssertionInputs\",\"name\":\"assertion\",\"type\":\"tuple\"},{\"internalType\":\"bytes32\",\"name\":\"expectedAssertionHash\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"withdrawalAddress\",\"type\":\"address\"}],\"name\":\"newStakeOnNewAssertion\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenAmount\",\"type\":\"uint256\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"prevPrevAssertionHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"sequencerBatchAcc\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"nextInboxPosition\",\"type\":\"uint64\"}],\"internalType\":\"structLegacyConfigData\",\"name\":\"configData\",\"type\":\"tuple\"}],\"internalType\":\"structLegacyBeforeStateData\",\"name\":\"beforeStateData\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"beforeState\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"afterState\",\"type\":\"tuple\"}],\"internalType\":\"structLegacyAssertionInputs\",\"name\":\"assertion\",\"type\":\"tuple\"},{\"internalType\":\"bytes32\",\"name\":\"expectedAssertionHash\",\"type\":\"bytes32\"}],\"name\":\"newStakeOnNewAssertion\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"prevPrevAssertionHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"sequencerBatchAcc\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"nextInboxPosition\",\"type\":\"uint64\"}],\"internalType\":\"structLegacyConfigData\",\"name\":\"configData\",\"type\":\"tuple\"}],\"internalType\":\"structLegacyBeforeStateData\",\"name\":\"beforeStateData\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"beforeState\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"afterState\",\"type\":\"tuple\"}],\"internalType\":\"structLegacyAssertionInputs\",\"name\":\"assertion\",\"type\":\"tuple\"},{\"internalType\":\"bytes32\",\"name\":\"expectedAssertionHash\",\"type\":\"bytes32\"}],\"name\":\"stakeOnNewAssertion\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"nextInboxPosition\",\"type\":\"uint64\"}],\"internalType\":\"structLegacyConfigData\",\"name\":\"configData\",\"type\":\"tuple\"}],\"name\":\"validateConfig\",\"outputs\":[],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// IRollupUserTransitionABI is the input ABI used to generate the binding from.
// Deprecated: Use IRollupUserTransitionMetaData.ABI instead.
var IRollupUserTransitionABI = IRollupUserTransitionMetaData.ABI

// IRollupUserTransition is an auto generated Go binding around an Ethereum contract.
type IRollupUserTransition struct {
	IRollupUserTransitionCaller     // Read-only binding to the contract
	IRollupUserTransitionTransactor // Write-only binding to the contract
	IRollupUserTransitionFilterer   // Log filterer for contract events
}

// IRollupUserTransitionCaller is an auto generated read-only Go binding around an Ethereum contract.
type IRollupUserTransitionCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IRollupUserTransitionTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IRollupUserTransitionTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IRollupUserTransitionFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IRollupUserTransitionFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IRollupUserTransitionSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IRollupUserTransitionSession struct {
	Contract     *IRollupUserTransition // Generic contract binding to set the session for
	CallOpts     bind.CallOpts          // Call options to use throughout this session
	TransactOpts bind.TransactOpts      // Transaction auth options to use throughout this session
}

// IRollupUserTransitionCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IRollupUserTransitionCallerSession struct {
	Contract *IRollupUserTransitionCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                // Call options to use throughout this session
}

// IRollupUserTransitionTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IRollupUserTransitionTransactorSession struct {
	Contract     *IRollupUserTransitionTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                // Transaction auth options to use throughout this session
}

// IRollupUserTransitionRaw is an auto generated low-level Go binding around an Ethereum contract.
type IRollupUserTransitionRaw struct {
	Contract *IRollupUserTransition // Generic contract binding to access the raw methods on
}

// IRollupUserTransitionCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IRollupUserTransitionCallerRaw struct {
	Contract *IRollupUserTransitionCaller // Generic read-only contract binding to access the raw methods on
}

// IRollupUserTransitionTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IRollupUserTransitionTransactorRaw struct {
	Contract *IRollupUserTransitionTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIRollupUserTransition creates a new instance of IRollupUserTransition, bound to a specific deployed contract.
func NewIRollupUserTransition(address common.Address, backend bind.ContractBackend) (*IRollupUserTransition, error) {
	contract, err := bindIRollupUserTransition(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IRollupUserTransition{IRollupUserTransitionCaller: IRollupUserTransitionCaller{contract: contract}, IRollupUserTransitionTransactor: IRollupUserTransitionTransactor{contract: contract}, IRollupUserTransitionFilterer: IRollupUserTransitionFilterer{contract: contract}}, nil
}

// NewIRollupUserTransitionCaller creates a new read-only instance of IRollupUserTransition, bound to a specific deployed contract.
func NewIRollupUserTransitionCaller(address common.Address, caller bind.ContractCaller) (*IRollupUserTransitionCaller, error) {
	contract, err := bindIRollupUserTransition(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IRollupUserTransitionCaller{contract: contract}, nil
}

// NewIRollupUserTransitionTransactor creates a new write-only instance of IRollupUserTransition, bound to a specific deployed contract.
func NewIRollupUserTransitionTransactor(address common.Address, transactor bind.ContractTransactor) (*IRollupUserTransitionTransactor, error) {
	contract, err := bindIRollupUserTransition(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IRollupUserTransitionTransactor{contract: contract}, nil
}

// NewIRollupUserTransitionFilterer creates a new log filterer instance of IRollupUserTransition, bound to a specific deployed contract.
func NewIRollupUserTransitionFilterer(address common.Address, filterer bind.ContractFilterer) (*IRollupUserTransitionFilterer, error) {
	contract, err := bindIRollupUserTransition(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IRollupUserTransitionFilterer{contract: contract}, nil
}

// bindIRollupUserTransition binds a generic wrapper to an already deployed contract.
func bindIRollupUserTransition(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IRollupUserTransitionMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IRollupUserTransition *IRollupUserTransitionRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IRollupUserTransition.Contract.IRollupUserTransitionCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IRollupUserTransition *IRollupUserTransitionRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IRollupUserTransition.Contract.IRollupUserTransitionTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IRollupUserTransition *IRollupUserTransitionRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IRollupUserTransition.Contract.IRollupUserTransitionTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IRollupUserTransition *IRollupUserTransitionCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IRollupUserTransition.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IRollupUserTransition *IRollupUserTransitionTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IRollupUserTransition.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IRollupUserTransition *IRollupUserTransitionTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IRollupUserTransition.Contract.contract.Transact(opts, method, params...)
}

// ValidateConfig is a free data retrieval call binding the contract method 0x04972af9.
//
// Solidity: function validateConfig(bytes32 assertionHash, (bytes32,uint256,address,uint64,uint64) configData) view returns()
func (_IRollupUserTransition *IRollupUserTransitionCaller) ValidateConfig(opts *bind.CallOpts, assertionHash [32]byte, configData LegacyConfigData) error {
	var out []interface{}
	err := _IRollupUserTransition.contract.Call(opts, &out, "validateConfig", assertionHash, configData)

	if err != nil {
		return err
	}

	return err

}

// ValidateConfig is a free data retrieval call binding the contract method 0x04972af9.
//
// Solidity: function validateConfig(bytes32 assertionHash, (bytes32,uint256,address,uint64,uint64) configData) view returns()
func (_IRollupUserTransition *IRollupUserTransitionSession) ValidateConfig(assertionHash [32]byte, configData LegacyConfigData) error {
	return _IRollupUserTransition.Contract.ValidateConfig(&_IRollupUserTransition.CallOpts, assertionHash, configData)
}

// ValidateConfig is a free data retrieval call binding the contract method 0x04972af9.
//
// Solidity: function validateConfig(bytes32 assertionHash, (bytes32,uint256,address,uint64,uint64) configData) view returns()
func (_IRollupUserTransition *IRollupUserTransitionCallerSession) ValidateConfig(assertionHash [32]byte, configData LegacyConfigData) error {
	return _IRollupUserTransition.Contract.ValidateConfig(&_IRollupUserTransition.CallOpts, assertionHash, configData)
}

// ConfirmAssertion is a paid mutator transaction binding the contract method 0x10b98a35.
//
// Solidity: function confirmAssertion(bytes32 assertionHash, bytes32 prevAssertionHash, ((bytes32[2],uint64[2]),uint8,bytes32) confirmState, bytes32 winningEdgeId, (bytes32,uint256,address,uint64,uint64) prevConfig, bytes32 inboxAcc) returns()
func (_IRollupUserTransition *IRollupUserTransitionTransactor) ConfirmAssertion(opts *bind.TransactOpts, assertionHash [32]byte, prevAssertionHash [32]byte, confirmState AssertionState, winningEdgeId [32]byte, prevConfig LegacyConfigData, inboxAcc [32]byte) (*types.Transaction, error) {
	return _IRollupUserTransition.contract.Transact(opts, "confirmAssertion", assertionHash, prevAssertionHash, confirmState, winningEdgeId, prevConfig, inboxAcc)
}

// ConfirmAssertion is a paid mutator transaction binding the contract method 0x10b98a35.
//
// Solidity: function confirmAssertion(bytes32 assertionHash, bytes32 prevAssertionHash, ((bytes32[2],uint64[2]),uint8,bytes32) confirmState, bytes32 winningEdgeId, (bytes32,uint256,address,uint64,uint64) prevConfig, bytes32 inboxAcc) returns()
func (_IRollupUserTransition *IRollupUserTransitionSession) ConfirmAssertion(assertionHash [32]byte, prevAssertionHash [32]byte, confirmState AssertionState, winningEdgeId [32]byte, prevConfig LegacyConfigData, inboxAcc [32]byte) (*types.Transaction, error) {
	return _IRollupUserTransition.Contract.ConfirmAssertion(&_IRollupUserTransition.TransactOpts, assertionHash, prevAssertionHash, confirmState, winningEdgeId, prevConfig, inboxAcc)
}

// ConfirmAssertion is a paid mutator transaction binding the contract method 0x10b98a35.
//
// Solidity: function confirmAssertion(bytes32 assertionHash, bytes32 prevAssertionHash, ((bytes32[2],uint64[2]),uint8,bytes32) confirmState, bytes32 winningEdgeId, (bytes32,uint256,address,uint64,uint64) prevConfig, bytes32 inboxAcc) returns()
func (_IRollupUserTransition *IRollupUserTransitionTransactorSession) ConfirmAssertion(assertionHash [32]byte, prevAssertionHash [32]byte, confirmState AssertionState, winningEdgeId [32]byte, prevConfig LegacyConfigData, inboxAcc [32]byte) (*types.Transaction, error) {
	return _IRollupUserTransition.Contract.ConfirmAssertion(&_IRollupUserTransition.TransactOpts, assertionHash, prevAssertionHash, confirmState, winningEdgeId, prevConfig, inboxAcc)
}

// FastConfirmNewAssertion is a paid mutator transaction binding the contract method 0x6420fb9f.
//
// Solidity: function fastConfirmNewAssertion(((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_IRollupUserTransition *IRollupUserTransitionTransactor) FastConfirmNewAssertion(opts *bind.TransactOpts, assertion LegacyAssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _IRollupUserTransition.contract.Transact(opts, "fastConfirmNewAssertion", assertion, expectedAssertionHash)
}

// FastConfirmNewAssertion is a paid mutator transaction binding the contract method 0x6420fb9f.
//
// Solidity: function fastConfirmNewAssertion(((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_IRollupUserTransition *IRollupUserTransitionSession) FastConfirmNewAssertion(assertion LegacyAssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _IRollupUserTransition.Contract.FastConfirmNewAssertion(&_IRollupUserTransition.TransactOpts, assertion, expectedAssertionHash)
}

// FastConfirmNewAssertion is a paid mutator transaction binding the contract method 0x6420fb9f.
//
// Solidity: function fastConfirmNewAssertion(((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_IRollupUserTransition *IRollupUserTransitionTransactorSession) FastConfirmNewAssertion(assertion LegacyAssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _IRollupUserTransition.Contract.FastConfirmNewAssertion(&_IRollupUserTransition.TransactOpts, assertion, expectedAssertionHash)
}

// NewStakeOnNewAssertion50f32f68 is a paid mutator transaction binding the contract method 0x50f32f68.
//
// Solidity: function newStakeOnNewAssertion(uint256 tokenAmount, ((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash, address withdrawalAddress) returns()
func (_IRollupUserTransition *IRollupUserTransitionTransactor) NewStakeOnNewAssertion50f32f68(opts *bind.TransactOpts, tokenAmount *big.Int, assertion LegacyAssertionInputs, expectedAssertionHash [32]byte, withdrawalAddress common.Address) (*types.Transaction, error) {
	return _IRollupUserTransition.contract.Transact(opts, "newStakeOnNewAssertion", tokenAmount, assertion, expectedAssertionHash, withdrawalAddress)
}

// NewStakeOnNewAssertion50f32f68 is a paid mutator transaction binding the contract method 0x50f32f68.
//
// Solidity: function newStakeOnNewAssertion(uint256 tokenAmount, ((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash, address withdrawalAddress) returns()
func (_IRollupUserTransition *IRollupUserTransitionSession) NewStakeOnNewAssertion50f32f68(tokenAmount *big.Int, assertion LegacyAssertionInputs, expectedAssertionHash [32]byte, withdrawalAddress common.Address) (*types.Transaction, error) {
	return _IRollupUserTransition.Contract.NewStakeOnNewAssertion50f32f68(&_IRollupUserTransition.TransactOpts, tokenAmount, assertion, expectedAssertionHash, withdrawalAddress)
}

// NewStakeOnNewAssertion50f32f68 is a paid mutator transaction binding the contract method 0x50f32f68.
//
// Solidity: function newStakeOnNewAssertion(uint256 tokenAmount, ((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash, address withdrawalAddress) returns()
func (_IRollupUserTransition *IRollupUserTransitionTransactorSession) NewStakeOnNewAssertion50f32f68(tokenAmount *big.Int, assertion LegacyAssertionInputs, expectedAssertionHash [32]byte, withdrawalAddress common.Address) (*types.Transaction, error) {
	return _IRollupUserTransition.Contract.NewStakeOnNewAssertion50f32f68(&_IRollupUserTransition.TransactOpts, tokenAmount, assertion, expectedAssertionHash, withdrawalAddress)
}

// NewStakeOnNewAssertion7300201c is a paid mutator transaction binding the contract method 0x7300201c.
//
// Solidity: function newStakeOnNewAssertion(uint256 tokenAmount, ((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_IRollupUserTransition *IRollupUserTransitionTransactor) NewStakeOnNewAssertion7300201c(opts *bind.TransactOpts, tokenAmount *big.Int, assertion LegacyAssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _IRollupUserTransition.contract.Transact(opts, "newStakeOnNewAssertion0", tokenAmount, assertion, expectedAssertionHash)
}

// NewStakeOnNewAssertion7300201c is a paid mutator transaction binding the contract method 0x7300201c.
//
// Solidity: function newStakeOnNewAssertion(uint256 tokenAmount, ((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_IRollupUserTransition *IRollupUserTransitionSession) NewStakeOnNewAssertion7300201c(tokenAmount *big.Int, assertion LegacyAssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _IRollupUserTransition.Contract.NewStakeOnNewAssertion7300201c(&_IRollupUserTransition.TransactOpts, tokenAmount, assertion, expectedAssertionHash)
}

// NewStakeOnNewAssertion7300201c is a paid mutator transaction binding the contract method 0x7300201c.
//
// Solidity: function newStakeOnNewAssertion(uint256 tokenAmount, ((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_IRollupUserTransition *IRollupUserTransitionTransactorSession) NewStakeOnNewAssertion7300201c(tokenAmount *big.Int, assertion LegacyAssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _IRollupUserTransition.Contract.NewStakeOnNewAssertion7300201c(&_IRollupUserTransition.TransactOpts, tokenAmount, assertion, expectedAssertionHash)
}

// StakeOnNewAssertion is a paid mutator transaction binding the contract method 0x3b86de19.
//
// Solidity: function stakeOnNewAssertion(((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_IRollupUserTransition *IRollupUserTransitionTransactor) StakeOnNewAssertion(opts *bind.TransactOpts, assertion LegacyAssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _IRollupUserTransition.contract.Transact(opts, "stakeOnNewAssertion", assertion, expectedAssertionHash)
}

// StakeOnNewAssertion is a paid mutator transaction binding the contract method 0x3b86de19.
//
// Solidity: function stakeOnNewAssertion(((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_IRollupUserTransition *IRollupUserTransitionSession) StakeOnNewAssertion(assertion LegacyAssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _IRollupUserTransition.Contract.StakeOnNewAssertion(&_IRollupUserTransition.TransactOpts, assertion, expectedAssertionHash)
}

// StakeOnNewAssertion is a paid mutator transaction binding the contract method 0x3b86de19.
//
// Solidity: function stakeOnNewAssertion(((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_IRollupUserTransition *IRollupUserTransitionTransactorSession) StakeOnNewAssertion(assertion LegacyAssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _IRollupUserTransition.Contract.StakeOnNewAssertion(&_IRollupUserTransition.TransactOpts, assertion, expectedAssertionHash)
}

// IRollupUserTransitionAssertionCreatedIterator is returned from FilterAssertionCreated and is used to iterate over the raw logs and unpacked data for AssertionCreated events raised by the IRollupUserTransition contract.
type IRollupUserTransitionAssertionCreatedIterator struct {
	Event *IRollupUserTransitionAssertionCreated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *IRollupUserTransitionAssertionCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IRollupUserTransitionAssertionCreated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(IRollupUserTransitionAssertionCreated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *IRollupUserTransitionAssertionCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IRollupUserTransitionAssertionCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IRollupUserTransitionAssertionCreated represents a AssertionCreated event raised by the IRollupUserTransition contract.
type IRollupUserTransitionAssertionCreated struct {
	AssertionHash              [32]byte
	ParentAssertionHash        [32]byte
	Assertion                  LegacyAssertionInputs
	AfterInboxBatchAcc         [32]byte
	TargetParentChainBlockHash [32]byte
	WasmModuleRoot             [32]byte
	RequiredStake              *big.Int
	ChallengeManager           common.Address
	ConfirmPeriodBlocks        uint64
	Raw                        types.Log // Blockchain specific contextual infos
}

// FilterAssertionCreated is a free log retrieval operation binding the contract event 0xb59d3830618879267e8336eefb56e7a24ea84e444d5472721e556ee7ec6729ec.
//
// Solidity: event AssertionCreated(bytes32 indexed assertionHash, bytes32 indexed parentAssertionHash, ((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 afterInboxBatchAcc, bytes32 targetParentChainBlockHash, bytes32 wasmModuleRoot, uint256 requiredStake, address challengeManager, uint64 confirmPeriodBlocks)
func (_IRollupUserTransition *IRollupUserTransitionFilterer) FilterAssertionCreated(opts *bind.FilterOpts, assertionHash [][32]byte, parentAssertionHash [][32]byte) (*IRollupUserTransitionAssertionCreatedIterator, error) {

	var assertionHashRule []interface{}
	for _, assertionHashItem := range assertionHash {
		assertionHashRule = append(assertionHashRule, assertionHashItem)
	}
	var parentAssertionHashRule []interface{}
	for _, parentAssertionHashItem := range parentAssertionHash {
		parentAssertionHashRule = append(parentAssertionHashRule, parentAssertionHashItem)
	}

	logs, sub, err := _IRollupUserTransition.contract.FilterLogs(opts, "AssertionCreated", assertionHashRule, parentAssertionHashRule)
	if err != nil {
		return nil, err
	}
	return &IRollupUserTransitionAssertionCreatedIterator{contract: _IRollupUserTransition.contract, event: "AssertionCreated", logs: logs, sub: sub}, nil
}

// WatchAssertionCreated is a free log subscription operation binding the contract event 0xb59d3830618879267e8336eefb56e7a24ea84e444d5472721e556ee7ec6729ec.
//
// Solidity: event AssertionCreated(bytes32 indexed assertionHash, bytes32 indexed parentAssertionHash, ((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 afterInboxBatchAcc, bytes32 targetParentChainBlockHash, bytes32 wasmModuleRoot, uint256 requiredStake, address challengeManager, uint64 confirmPeriodBlocks)
func (_IRollupUserTransition *IRollupUserTransitionFilterer) WatchAssertionCreated(opts *bind.WatchOpts, sink chan<- *IRollupUserTransitionAssertionCreated, assertionHash [][32]byte, parentAssertionHash [][32]byte) (event.Subscription, error) {

	var assertionHashRule []interface{}
	for _, assertionHashItem := range assertionHash {
		assertionHashRule = append(assertionHashRule, assertionHashItem)
	}
	var parentAssertionHashRule []interface{}
	for _, parentAssertionHashItem := range parentAssertionHash {
		parentAssertionHashRule = append(parentAssertionHashRule, parentAssertionHashItem)
	}

	logs, sub, err := _IRollupUserTransition.contract.WatchLogs(opts, "AssertionCreated", assertionHashRule, parentAssertionHashRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IRollupUserTransitionAssertionCreated)
				if err := _IRollupUserTransition.contract.UnpackLog(event, "AssertionCreated", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseAssertionCreated is a log parse operation binding the contract event 0xb59d3830618879267e8336eefb56e7a24ea84e444d5472721e556ee7ec6729ec.
//
// Solidity: event AssertionCreated(bytes32 indexed assertionHash, bytes32 indexed parentAssertionHash, ((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 afterInboxBatchAcc, bytes32 targetParentChainBlockHash, bytes32 wasmModuleRoot, uint256 requiredStake, address challengeManager, uint64 confirmPeriodBlocks)
func (_IRollupUserTransition *IRollupUserTransitionFilterer) ParseAssertionCreated(log types.Log) (*IRollupUserTransitionAssertionCreated, error) {
	event := new(IRollupUserTransitionAssertionCreated)
	if err := _IRollupUserTransition.contract.UnpackLog(event, "AssertionCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// LegacyRollupLibMetaData contains all meta data concerning the LegacyRollupLib contract.
var LegacyRollupLibMetaData = &bind.MetaData{
	ABI: "[]",
	Bin: "0x602d6037600b82828239805160001a607314602a57634e487b7160e01b600052600060045260246000fd5b30600052607381538281f3fe73000000000000000000000000000000000000000030146080604052600080fdfea164736f6c6343000811000a",
}

// LegacyRollupLibABI is the input ABI used to generate the binding from.
// Deprecated: Use LegacyRollupLibMetaData.ABI instead.
var LegacyRollupLibABI = LegacyRollupLibMetaData.ABI

// LegacyRollupLibBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use LegacyRollupLibMetaData.Bin instead.
var LegacyRollupLibBin = LegacyRollupLibMetaData.Bin

// DeployLegacyRollupLib deploys a new Ethereum contract, binding an instance of LegacyRollupLib to it.
func DeployLegacyRollupLib(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *LegacyRollupLib, error) {
	parsed, err := LegacyRollupLibMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(LegacyRollupLibBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &LegacyRollupLib{LegacyRollupLibCaller: LegacyRollupLibCaller{contract: contract}, LegacyRollupLibTransactor: LegacyRollupLibTransactor{contract: contract}, LegacyRollupLibFilterer: LegacyRollupLibFilterer{contract: contract}}, nil
}

// LegacyRollupLib is an auto generated Go binding around an Ethereum contract.
type LegacyRollupLib struct {
	LegacyRollupLibCaller     // Read-only binding to the contract
	LegacyRollupLibTransactor // Write-only binding to the contract
	LegacyRollupLibFilterer   // Log filterer for contract events
}

// LegacyRollupLibCaller is an auto generated read-only Go binding around an Ethereum contract.
type LegacyRollupLibCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// LegacyRollupLibTransactor is an auto generated write-only Go binding around an Ethereum contract.
type LegacyRollupLibTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// LegacyRollupLibFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type LegacyRollupLibFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// LegacyRollupLibSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type LegacyRollupLibSession struct {
	Contract     *LegacyRollupLib  // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// LegacyRollupLibCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type LegacyRollupLibCallerSession struct {
	Contract *LegacyRollupLibCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts          // Call options to use throughout this session
}

// LegacyRollupLibTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type LegacyRollupLibTransactorSession struct {
	Contract     *LegacyRollupLibTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts          // Transaction auth options to use throughout this session
}

// LegacyRollupLibRaw is an auto generated low-level Go binding around an Ethereum contract.
type LegacyRollupLibRaw struct {
	Contract *LegacyRollupLib // Generic contract binding to access the raw methods on
}

// LegacyRollupLibCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type LegacyRollupLibCallerRaw struct {
	Contract *LegacyRollupLibCaller // Generic read-only contract binding to access the raw methods on
}

// LegacyRollupLibTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type LegacyRollupLibTransactorRaw struct {
	Contract *LegacyRollupLibTransactor // Generic write-only contract binding to access the raw methods on
}

// NewLegacyRollupLib creates a new instance of LegacyRollupLib, bound to a specific deployed contract.
func NewLegacyRollupLib(address common.Address, backend bind.ContractBackend) (*LegacyRollupLib, error) {
	contract, err := bindLegacyRollupLib(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &LegacyRollupLib{LegacyRollupLibCaller: LegacyRollupLibCaller{contract: contract}, LegacyRollupLibTransactor: LegacyRollupLibTransactor{contract: contract}, LegacyRollupLibFilterer: LegacyRollupLibFilterer{contract: contract}}, nil
}

// NewLegacyRollupLibCaller creates a new read-only instance of LegacyRollupLib, bound to a specific deployed contract.
func NewLegacyRollupLibCaller(address common.Address, caller bind.ContractCaller) (*LegacyRollupLibCaller, error) {
	contract, err := bindLegacyRollupLib(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &LegacyRollupLibCaller{contract: contract}, nil
}

// NewLegacyRollupLibTransactor creates a new write-only instance of LegacyRollupLib, bound to a specific deployed contract.
func NewLegacyRollupLibTransactor(address common.Address, transactor bind.ContractTransactor) (*LegacyRollupLibTransactor, error) {
	contract, err := bindLegacyRollupLib(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &LegacyRollupLibTransactor{contract: contract}, nil
}

// NewLegacyRollupLibFilterer creates a new log filterer instance of LegacyRollupLib, bound to a specific deployed contract.
func NewLegacyRollupLibFilterer(address common.Address, filterer bind.ContractFilterer) (*LegacyRollupLibFilterer, error) {
	contract, err := bindLegacyRollupLib(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &LegacyRollupLibFilterer{contract: contract}, nil
}

// bindLegacyRollupLib binds a generic wrapper to an already deployed contract.
func bindLegacyRollupLib(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := LegacyRollupLibMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_LegacyRollupLib *LegacyRollupLibRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _LegacyRollupLib.Contract.LegacyRollupLibCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_LegacyRollupLib *LegacyRollupLibRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _LegacyRollupLib.Contract.LegacyRollupLibTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_LegacyRollupLib *LegacyRollupLibRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _LegacyRollupLib.Contract.LegacyRollupLibTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_LegacyRollupLib *LegacyRollupLibCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _LegacyRollupLib.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_LegacyRollupLib *LegacyRollupLibTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _LegacyRollupLib.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_LegacyRollupLib *LegacyRollupLibTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _LegacyRollupLib.Contract.contract.Transact(opts, method, params...)
}

// RollupAdminLogicTransitionalMetaData contains all meta data concerning the RollupAdminLogicTransitional contract.
var RollupAdminLogicTransitionalMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"previousAdmin\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newAdmin\",\"type\":\"address\"}],\"name\":\"AdminChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"anyTrustFastConfirmer\",\"type\":\"address\"}],\"name\":\"AnyTrustFastConfirmerSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"blockHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"sendRoot\",\"type\":\"bytes32\"}],\"name\":\"AssertionConfirmed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"parentAssertionHash\",\"type\":\"bytes32\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"prevPrevAssertionHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"sequencerBatchAcc\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"nextInboxPosition\",\"type\":\"uint64\"}],\"internalType\":\"structLegacyConfigData\",\"name\":\"configData\",\"type\":\"tuple\"}],\"internalType\":\"structLegacyBeforeStateData\",\"name\":\"beforeStateData\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"beforeState\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"afterState\",\"type\":\"tuple\"}],\"indexed\":false,\"internalType\":\"structLegacyAssertionInputs\",\"name\":\"assertion\",\"type\":\"tuple\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"afterInboxBatchAcc\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"targetParentChainBlockHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"}],\"name\":\"AssertionCreated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"parentAssertionHash\",\"type\":\"bytes32\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"prevPrevAssertionHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"sequencerBatchAcc\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"bytes32\",\"name\":\"targetParentChainBlockHash\",\"type\":\"bytes32\"}],\"internalType\":\"structConfigData\",\"name\":\"configData\",\"type\":\"tuple\"}],\"internalType\":\"structBeforeStateData\",\"name\":\"beforeStateData\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"beforeState\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"afterState\",\"type\":\"tuple\"}],\"indexed\":false,\"internalType\":\"structAssertionInputs\",\"name\":\"assertion\",\"type\":\"tuple\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"afterInboxBatchAcc\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"targetParentChainBlockHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"}],\"name\":\"AssertionCreated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"}],\"name\":\"AssertionForceConfirmed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"}],\"name\":\"AssertionForceCreated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newBaseStake\",\"type\":\"uint256\"}],\"name\":\"BaseStakeSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"beacon\",\"type\":\"address\"}],\"name\":\"BeaconUpgraded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"}],\"name\":\"ChallengeManagerSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"newConfirmPeriod\",\"type\":\"uint64\"}],\"name\":\"ConfirmPeriodBlocksSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"inbox\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"enabled\",\"type\":\"bool\"}],\"name\":\"DelayedInboxSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"inbox\",\"type\":\"address\"}],\"name\":\"InboxSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"version\",\"type\":\"uint8\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newLoserStakerEscrow\",\"type\":\"address\"}],\"name\":\"LoserStakeEscrowSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newPeriod\",\"type\":\"uint256\"}],\"name\":\"MinimumAssertionPeriodSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"outbox\",\"type\":\"address\"}],\"name\":\"OldOutboxRemoved\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"outbox\",\"type\":\"address\"}],\"name\":\"OutboxSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"challengeIndex\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"asserter\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"challenger\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"challengedAssertion\",\"type\":\"uint64\"}],\"name\":\"RollupChallengeStarted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"machineHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"chainId\",\"type\":\"uint256\"}],\"name\":\"RollupInitialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newSequencerInbox\",\"type\":\"address\"}],\"name\":\"SequencerInboxSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"staker\",\"type\":\"address[]\"}],\"name\":\"StakersForceRefunded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"implementation\",\"type\":\"address\"}],\"name\":\"Upgraded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"implementation\",\"type\":\"address\"}],\"name\":\"UpgradedSecondary\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"withdrawalAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"initialBalance\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"finalBalance\",\"type\":\"uint256\"}],\"name\":\"UserStakeUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"initialBalance\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"finalBalance\",\"type\":\"uint256\"}],\"name\":\"UserWithdrawableFundsUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"newPeriod\",\"type\":\"uint256\"}],\"name\":\"ValidatorAfkBlocksSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bool\",\"name\":\"_validatorWhitelistDisabled\",\"type\":\"bool\"}],\"name\":\"ValidatorWhitelistDisabledSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address[]\",\"name\":\"validators\",\"type\":\"address[]\"},{\"indexed\":false,\"internalType\":\"bool[]\",\"name\":\"enabled\",\"type\":\"bool[]\"}],\"name\":\"ValidatorsSet\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"newWasmModuleRoot\",\"type\":\"bytes32\"}],\"name\":\"WasmModuleRootSet\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"_stakerMap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountStaked\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"latestStakedAssertion\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"index\",\"type\":\"uint64\"},{\"internalType\":\"bool\",\"name\":\"isStaked\",\"type\":\"bool\"},{\"internalType\":\"address\",\"name\":\"withdrawalAddress\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"staker\",\"type\":\"address\"}],\"name\":\"amountStaked\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"anyTrustFastConfirmer\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"baseStake\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"bridge\",\"outputs\":[{\"internalType\":\"contractIBridge\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"chainId\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"challengeGracePeriodBlocks\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"challengeManager\",\"outputs\":[{\"internalType\":\"contractIEdgeChallengeManager\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"confirmPeriodBlocks\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"newBaseStake\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"latestTargetParentChainBlockHash\",\"type\":\"bytes32\"}],\"name\":\"decreaseBaseStake\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"parentAssertionHash\",\"type\":\"bytes32\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"confirmState\",\"type\":\"tuple\"},{\"internalType\":\"bytes32\",\"name\":\"inboxAcc\",\"type\":\"bytes32\"}],\"name\":\"forceConfirmAssertion\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"prevAssertionHash\",\"type\":\"bytes32\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"prevPrevAssertionHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"sequencerBatchAcc\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"bytes32\",\"name\":\"targetParentChainBlockHash\",\"type\":\"bytes32\"}],\"internalType\":\"structConfigData\",\"name\":\"configData\",\"type\":\"tuple\"}],\"internalType\":\"structBeforeStateData\",\"name\":\"beforeStateData\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"beforeState\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"afterState\",\"type\":\"tuple\"}],\"internalType\":\"structAssertionInputs\",\"name\":\"assertion\",\"type\":\"tuple\"},{\"internalType\":\"bytes32\",\"name\":\"expectedAssertionHash\",\"type\":\"bytes32\"}],\"name\":\"forceCreateAssertion\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"prevAssertionHash\",\"type\":\"bytes32\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"prevPrevAssertionHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"sequencerBatchAcc\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"nextInboxPosition\",\"type\":\"uint64\"}],\"internalType\":\"structLegacyConfigData\",\"name\":\"configData\",\"type\":\"tuple\"}],\"internalType\":\"structLegacyBeforeStateData\",\"name\":\"beforeStateData\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"beforeState\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"afterState\",\"type\":\"tuple\"}],\"internalType\":\"structLegacyAssertionInputs\",\"name\":\"assertion\",\"type\":\"tuple\"},{\"internalType\":\"bytes32\",\"name\":\"expectedAssertionHash\",\"type\":\"bytes32\"}],\"name\":\"forceCreateAssertion\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"staker\",\"type\":\"address[]\"}],\"name\":\"forceRefundStaker\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"genesisAssertionHash\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"}],\"name\":\"getAssertion\",\"outputs\":[{\"components\":[{\"internalType\":\"uint64\",\"name\":\"firstChildBlock\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"secondChildBlock\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"createdAtBlock\",\"type\":\"uint64\"},{\"internalType\":\"bool\",\"name\":\"isFirstChild\",\"type\":\"bool\"},{\"internalType\":\"enumAssertionStatus\",\"name\":\"status\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"configHash\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionNode\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"}],\"name\":\"getAssertionCreationBlockForLogLookup\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"}],\"name\":\"getFirstChildCreationBlock\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"}],\"name\":\"getSecondChildCreationBlock\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"staker\",\"type\":\"address\"}],\"name\":\"getStaker\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"amountStaked\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"latestStakedAssertion\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"index\",\"type\":\"uint64\"},{\"internalType\":\"bool\",\"name\":\"isStaked\",\"type\":\"bool\"},{\"internalType\":\"address\",\"name\":\"withdrawalAddress\",\"type\":\"address\"}],\"internalType\":\"structIRollupCore.Staker\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"stakerNum\",\"type\":\"uint64\"}],\"name\":\"getStakerAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getValidators\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"inbox\",\"outputs\":[{\"internalType\":\"contractIInboxBase\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"newBaseStake\",\"type\":\"uint256\"}],\"name\":\"increaseBaseStake\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"address\",\"name\":\"stakeToken\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"baseStake\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"owner\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"loserStakeEscrow\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"chainId\",\"type\":\"uint256\"},{\"internalType\":\"string\",\"name\":\"chainConfig\",\"type\":\"string\"},{\"internalType\":\"uint256\",\"name\":\"minimumAssertionPeriod\",\"type\":\"uint256\"},{\"internalType\":\"uint64\",\"name\":\"validatorAfkBlocks\",\"type\":\"uint64\"},{\"internalType\":\"uint256[]\",\"name\":\"miniStakeValues\",\"type\":\"uint256[]\"},{\"components\":[{\"internalType\":\"uint256\",\"name\":\"delayBlocks\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"futureBlocks\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"delaySeconds\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"futureSeconds\",\"type\":\"uint256\"}],\"internalType\":\"structISequencerInbox.MaxTimeVariation\",\"name\":\"sequencerInboxMaxTimeVariation\",\"type\":\"tuple\"},{\"internalType\":\"uint256\",\"name\":\"layerZeroBlockEdgeHeight\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"layerZeroBigStepEdgeHeight\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"layerZeroSmallStepEdgeHeight\",\"type\":\"uint256\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"genesisAssertionState\",\"type\":\"tuple\"},{\"internalType\":\"address\",\"name\":\"anyTrustFastConfirmer\",\"type\":\"address\"},{\"internalType\":\"uint8\",\"name\":\"numBigStepLevel\",\"type\":\"uint8\"},{\"internalType\":\"uint64\",\"name\":\"challengeGracePeriodBlocks\",\"type\":\"uint64\"},{\"components\":[{\"internalType\":\"uint64\",\"name\":\"threshold\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"max\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"replenishRateInBasis\",\"type\":\"uint64\"}],\"internalType\":\"structBufferConfig\",\"name\":\"bufferConfig\",\"type\":\"tuple\"},{\"internalType\":\"uint256\",\"name\":\"dataCostEstimate\",\"type\":\"uint256\"}],\"internalType\":\"structConfig\",\"name\":\"config\",\"type\":\"tuple\"},{\"components\":[{\"internalType\":\"contractIBridge\",\"name\":\"bridge\",\"type\":\"address\"},{\"internalType\":\"contractISequencerInbox\",\"name\":\"sequencerInbox\",\"type\":\"address\"},{\"internalType\":\"contractIInboxBase\",\"name\":\"inbox\",\"type\":\"address\"},{\"internalType\":\"contractIOutbox\",\"name\":\"outbox\",\"type\":\"address\"},{\"internalType\":\"contractIRollupEventInbox\",\"name\":\"rollupEventInbox\",\"type\":\"address\"},{\"internalType\":\"contractIEdgeChallengeManager\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"rollupAdminLogic\",\"type\":\"address\"},{\"internalType\":\"contractIRollupUser\",\"name\":\"rollupUserLogic\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"validatorWalletCreator\",\"type\":\"address\"},{\"internalType\":\"contractIMelConfig\",\"name\":\"melConfig\",\"type\":\"address\"}],\"internalType\":\"structContractDependencies\",\"name\":\"connectedContracts\",\"type\":\"tuple\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"}],\"name\":\"isFirstChild\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"}],\"name\":\"isPending\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"staker\",\"type\":\"address\"}],\"name\":\"isStaked\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"validator\",\"type\":\"address\"}],\"name\":\"isValidator\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"latestConfirmed\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"staker\",\"type\":\"address\"}],\"name\":\"latestStakedAssertion\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"loserStakeEscrow\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"melConfig\",\"outputs\":[{\"internalType\":\"contractIMelConfig\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"minimumAssertionPeriod\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"outbox\",\"outputs\":[{\"internalType\":\"contractIOutbox\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"pause\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_melConfig\",\"type\":\"address\"}],\"name\":\"postUpgradeInit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"proxiableUUID\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_outbox\",\"type\":\"address\"}],\"name\":\"removeOldOutbox\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"resume\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rollupDeploymentBlock\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rollupEventInbox\",\"outputs\":[{\"internalType\":\"contractIRollupEventInbox\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"sequencerInbox\",\"outputs\":[{\"internalType\":\"contractISequencerInbox\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_anyTrustFastConfirmer\",\"type\":\"address\"}],\"name\":\"setAnyTrustFastConfirmer\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_challengeManager\",\"type\":\"address\"}],\"name\":\"setChallengeManager\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"newConfirmPeriod\",\"type\":\"uint64\"}],\"name\":\"setConfirmPeriodBlocks\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_inbox\",\"type\":\"address\"},{\"internalType\":\"bool\",\"name\":\"_enabled\",\"type\":\"bool\"}],\"name\":\"setDelayedInbox\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIInboxBase\",\"name\":\"newInbox\",\"type\":\"address\"}],\"name\":\"setInbox\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newLoserStakerEscrow\",\"type\":\"address\"}],\"name\":\"setLoserStakeEscrow\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"newPeriod\",\"type\":\"uint256\"}],\"name\":\"setMinimumAssertionPeriod\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"contractIOutbox\",\"name\":\"_outbox\",\"type\":\"address\"}],\"name\":\"setOutbox\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newOwner\",\"type\":\"address\"}],\"name\":\"setOwner\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_sequencerInbox\",\"type\":\"address\"}],\"name\":\"setSequencerInbox\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address[]\",\"name\":\"_validator\",\"type\":\"address[]\"},{\"internalType\":\"bool[]\",\"name\":\"_val\",\"type\":\"bool[]\"}],\"name\":\"setValidator\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"newAfkBlocks\",\"type\":\"uint64\"}],\"name\":\"setValidatorAfkBlocks\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bool\",\"name\":\"_validatorWhitelistDisabled\",\"type\":\"bool\"}],\"name\":\"setValidatorWhitelistDisabled\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"newWasmModuleRoot\",\"type\":\"bytes32\"}],\"name\":\"setWasmModuleRoot\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"stakeToken\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"stakerCount\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalWithdrawableFunds\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newImplementation\",\"type\":\"address\"}],\"name\":\"upgradeSecondaryTo\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newImplementation\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"upgradeSecondaryToAndCall\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newImplementation\",\"type\":\"address\"}],\"name\":\"upgradeTo\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"newImplementation\",\"type\":\"address\"},{\"internalType\":\"bytes\",\"name\":\"data\",\"type\":\"bytes\"}],\"name\":\"upgradeToAndCall\",\"outputs\":[],\"stateMutability\":\"payable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"state\",\"type\":\"tuple\"},{\"internalType\":\"bytes32\",\"name\":\"prevAssertionHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"inboxAcc\",\"type\":\"bytes32\"}],\"name\":\"validateAssertionHash\",\"outputs\":[],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"nextInboxPosition\",\"type\":\"uint64\"}],\"internalType\":\"structLegacyConfigData\",\"name\":\"configData\",\"type\":\"tuple\"}],\"name\":\"validateConfig\",\"outputs\":[],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"bytes32\",\"name\":\"targetParentChainBlockHash\",\"type\":\"bytes32\"}],\"internalType\":\"structConfigData\",\"name\":\"configData\",\"type\":\"tuple\"}],\"name\":\"validateConfig\",\"outputs\":[],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"validatorAfkBlocks\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"validatorWalletCreator\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"validatorWhitelistDisabled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"wasmModuleRoot\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"}],\"name\":\"withdrawableFunds\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"staker\",\"type\":\"address\"}],\"name\":\"withdrawalAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x60c0604052620000196200003660201b62002e5b1760201c565b15156080523060a0523480156200002f57600080fd5b5062000104565b60408051600481526024810182526020810180516001600160e01b03166302881c7960e11b179052905160009182918291606491620000769190620000d3565b600060405180830381855afa9150503d8060008114620000b3576040519150601f19603f3d011682016040523d82523d6000602084013e620000b8565b606091505b5091509150818015620000cc575080516020145b9250505090565b6000825160005b81811015620000f65760208186018101518583015201620000da565b506000920191825250919050565b60805160a051615d116200019360003960008181610e4e01528181610e9701528181611185015281816111c5015281816112410152818161128101528181612072015281816120b2015281816121b2015281816126b8015281816126f80152818161296801526129a8015260008181610f8f01528181611bda015281816144740152614a700152615d116000f3fe6080604052600436106103715760003560e01c80637c75c298116101c9578063c474d2c5116100fe578063c474d2c514610b38578063ce11e6ab14610b58578063ce66d05c14610b78578063d13666eb14610b98578063dff6978714610bb8578063e51019a614610bcd578063e531d8c714610bed578063e6b3082c14610c0d578063e78cea9214610c34578063e8bd492214610c54578063ee35f32714610cf5578063ef40a67014610d0a578063f065de3f14610d40578063f112cea314610d60578063facd743b14610d80578063fb0e722b14610da0578063fc8ffa0314610dc0578063fe1902f514610de0578063ff204f3b14610e0057600080fd5b80637c75c2981461080c5780638456cb591461082c57806384728cd014610841578063883028841461088457806389384960146108b15780638c69f782146108d15780638ee1a126146108f1578063948d6588146109075780639846129a146109275780639a7b45561461093a5780639a8a05921461095a578063a23c44b114610970578063a2b4f1d814610a76578063a3ffb77214610a96578063aa38a6e714610ab6578063b7626e7314610ad6578063b7ab4db514610af6578063bc45e0ae14610b1857600080fd5b80633c37055b116102aa5780633c37055b146105f05780633d64074a1461061057806345e38b641461063057806347fb24c5146106465780634f1ef286146106665780634f61f8501461067957806351ed6a301461069957806352d1902d146106b957806353b60c4a146106ce57806355840a58146106ee578063567ca41b1461071357806356bbc9e6146107335780635bf03833146107535780635c975abb146107735780636177fd181461078b57806365f7f80d146107ab5780636ddd3744146107c057806371ef232c146107e057806376e7e23b146107f657600080fd5b8063023a96fe14610376578063046f7da2146103ac57806304972af9146103c35780630d40a0fd146103e35780630d561b3714610403578063117155851461042357806312ab3d3b1461045057806313af40351461047a57806313c56ca71461049a5780631b1689e9146104c85780632abdd230146104de5780632e7acfa6146104fe5780632f30cabd1461051e578063308362281461055457806332b7eefb14610574578063353325e0146105945780633659cfe6146105a95780633be680ea146105c9575b600080fd5b34801561038257600080fd5b50606954610396906001600160a01b031681565b6040516103a39190614e90565b60405180910390f35b3480156103b857600080fd5b506103c1610e20565b005b3480156103cf57600080fd5b506103c16103de366004614ebc565b610e2a565b3480156103ef57600080fd5b506103c16103fe366004614efe565b610e44565b34801561040f57600080fd5b506103c161041e366004614efe565b610f0c565b34801561042f57600080fd5b5061044361043e366004614f1b565b610f67565b6040516103a39190614f34565b34801561045c57600080fd5b50607b5461046a9060ff1681565b60405190151581526020016103a3565b34801561048657600080fd5b506103c1610495366004614efe565b610f82565b3480156104a657600080fd5b506104ba6104b5366004614f1b565b610f8b565b6040519081526020016103a3565b3480156104d457600080fd5b506104ba607a5481565b3480156104ea57600080fd5b506104ba6104f9366004614efe565b6110c0565b34801561050a57600080fd5b50606654610443906001600160401b031681565b34801561052a57600080fd5b506104ba610539366004614efe565b6001600160a01b031660009081526078602052604090205490565b34801561056057600080fd5b5061046a61056f366004614f1b565b6110de565b34801561058057600080fd5b506103c161058f366004614f5b565b6110fa565b3480156105a057600080fd5b506104ba61113f565b3480156105b557600080fd5b506103c16105c4366004614efe565b61117b565b3480156105d557600080fd5b5060695461044390600160a01b90046001600160401b031681565b3480156105fc57600080fd5b506103c161060b366004614f93565b611237565b34801561061c57600080fd5b506103c161062b366004614ff4565b611d02565b34801561063c57600080fd5b506104ba60715481565b34801561065257600080fd5b506103c1610661366004615024565b611fc7565b6103c16106743660046150cb565b612068565b34801561068557600080fd5b506103c1610694366004614efe565b612114565b3480156106a557600080fd5b50607054610396906001600160a01b031681565b3480156106c557600080fd5b506104ba6121a5565b3480156106da57600080fd5b506103c16106e9366004614efe565b612253565b3480156106fa57600080fd5b50607b546103969061010090046001600160a01b031681565b34801561071f57600080fd5b506103c161072e366004614efe565b61229e565b34801561073f57600080fd5b5061044361074e366004614f1b565b61237d565b34801561075f57600080fd5b506103c161076e366004615184565b61239f565b34801561077f57600080fd5b5060335460ff1661046a565b34801561079757600080fd5b5061046a6107a6366004614efe565b6123e4565b3480156107b757600080fd5b506074546104ba565b3480156107cc57600080fd5b506103966107db3660046151db565b61240c565b3480156107ec57600080fd5b506104ba60795481565b34801561080257600080fd5b506104ba60675481565b34801561081857600080fd5b506103c1610827366004615241565b612445565b34801561083857600080fd5b506103c161251a565b34801561084d57600080fd5b5061039661085c366004614efe565b6001600160a01b03908116600090815260776020526040902060020154600160481b90041690565b34801561089057600080fd5b506108a461089f366004614f1b565b612522565b6040516103a39190615298565b3480156108bd57600080fd5b506103c16108cc366004614f1b565b6125c3565b3480156108dd57600080fd5b506103c16108ec366004614f1b565b6125f8565b3480156108fd57600080fd5b506104ba60685481565b34801561091357600080fd5b506103c1610922366004614f1b565b612679565b6103c16109353660046150cb565b6126ae565b34801561094657600080fd5b506103c1610955366004614f5b565b61275a565b34801561096657600080fd5b506104ba60655481565b34801561097c57600080fd5b50610a2561098b366004614efe565b6040805160a081018252600080825260208201819052918101829052606081018290526080810191909152506001600160a01b03908116600090815260776020908152604091829020825160a08101845281548152600182015492810192909252600201546001600160401b0381169282019290925260ff600160401b83041615156060820152600160481b909104909116608082015290565b6040516103a3919081518152602080830151908201526040808301516001600160401b0316908201526060808301511515908201526080918201516001600160a01b03169181019190915260a00190565b348015610a8257600080fd5b506103c1610a913660046152ff565b61276d565b348015610aa257600080fd5b506103c1610ab136600461531c565b6127ae565b348015610ac257600080fd5b50606d54610396906001600160a01b031681565b348015610ae257600080fd5b506103c1610af1366004614efe565b612902565b348015610b0257600080fd5b50610b0b61294d565b6040516103a39190615387565b348015610b2457600080fd5b50606e54610396906001600160a01b031681565b348015610b4457600080fd5b506103c1610b53366004614efe565b61295e565b348015610b6457600080fd5b50606c54610396906001600160a01b031681565b348015610b8457600080fd5b506103c1610b933660046151db565b612b27565b348015610ba457600080fd5b506103c1610bb3366004614ebc565b612bc4565b348015610bc457600080fd5b50607654610443565b348015610bd957600080fd5b506103c1610be83660046153d4565b612bda565b348015610bf957600080fd5b5061046a610c08366004614f1b565b612c40565b348015610c1957600080fd5b5060665461044390600160401b90046001600160401b031681565b348015610c4057600080fd5b50606b54610396906001600160a01b031681565b348015610c6057600080fd5b50610cb6610c6f366004614efe565b6077602052600090815260409020805460018201546002909201549091906001600160401b03811690600160401b810460ff1690600160481b90046001600160a01b031685565b6040805195865260208601949094526001600160401b039092169284019290925290151560608301526001600160a01b0316608082015260a0016103a3565b348015610d0157600080fd5b50610396612c70565b348015610d1657600080fd5b506104ba610d25366004614efe565b6001600160a01b031660009081526077602052604090205490565b348015610d4c57600080fd5b50606f54610396906001600160a01b031681565b348015610d6c57600080fd5b506103c1610d7b3660046151db565b612cde565b348015610d8c57600080fd5b5061046a610d9b366004614efe565b612d32565b348015610dac57600080fd5b50606a54610396906001600160a01b031681565b348015610dcc57600080fd5b506103c1610ddb366004614efe565b612d3f565b348015610dec57600080fd5b50607d54610396906001600160a01b031681565b348015610e0c57600080fd5b506103c1610e1b366004614efe565b612db0565b610e28612ef3565b565b610e4081610e3784612f3f565b60010154612f9e565b5050565b6001600160a01b037f0000000000000000000000000000000000000000000000000000000000000000163003610e955760405162461bcd60e51b8152600401610e8c90615412565b60405180910390fd5b7f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316610ec7613022565b6001600160a01b031614610eed5760405162461bcd60e51b8152600401610e8c9061545e565b60408051600080825260208201909252610f0991839190613043565b50565b607b8054610100600160a81b0319166101006001600160a01b038416021790556040517fd3ab4cbe1b6f519eb43f09ded17a12e81b811e297063ada2d65dddef5b612c7c90610f5c908390614e90565b60405180910390a150565b6000610f7282612f3f565b546001600160401b031692915050565b610f09816131d4565b60007f000000000000000000000000000000000000000000000000000000000000000015611004576000828152607c602052604090205480610ffe5760405162461bcd60e51b815260206004820152600c60248201526b2727afa0a9a9a2a92a24a7a760a11b6044820152606401610e8c565b92915050565b600061100f83612f3f565b6040805160c08101825282546001600160401b038082168352600160401b820481166020840152600160801b8204169282019290925260ff600160c01b83048116151560608301529293506110a492909184916080840191600160c81b900416600281111561108057611080615282565b600281111561109157611091615282565b8152602001600182015481525050613228565b54600160801b90046001600160401b031692915050565b919050565b6001600160a01b031660009081526077602052604090206001015490565b60006110e982612f3f565b54600160c01b900460ff1692915050565b611102613283565b61110d8284836132cc565b505060405181907fe5256bb4fdac498ff91fac1e162648b613c54eae8e784a5e73ca9ffcb0a08a6e90600090a2505050565b6000611149614d8d565b604080516060810182528281526001602082015260009181018290529080611172818481613374565b94505050505090565b6001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001630036111c35760405162461bcd60e51b8152600401610e8c90615412565b7f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03166111f5613022565b6001600160a01b03161461121b5760405162461bcd60e51b8152600401610e8c9061545e565b60408051600080825260208201909252610f099183919061338d565b6001600160a01b037f000000000000000000000000000000000000000000000000000000000000000016300361127f5760405162461bcd60e51b8152600401610e8c90615412565b7f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03166112b1613022565b6001600160a01b0316146112d75760405162461bcd60e51b8152600401610e8c9061545e565b600054610100900460ff16158080156112f75750600054600160ff909116105b806113185750611306306134f8565b158015611318575060005460ff166001145b61137b5760405162461bcd60e51b815260206004820152602e60248201527f496e697469616c697a61626c653a20636f6e747261637420697320616c72656160448201526d191e481a5b9a5d1a585b1a5e995960921b6064820152608401610e8c565b6000805460ff19166001179055801561139e576000805461ff0019166101001790555b43607a556113af6020830183614efe565b606b80546001600160a01b0319166001600160a01b03929092169190911790556113dc6020830183614efe565b6001600160a01b03166347fb24c56113fa6060850160408601614efe565b60016040518363ffffffff1660e01b81526004016114199291906154aa565b600060405180830381600087803b15801561143357600080fd5b505af1158015611447573d6000803e3d6000fd5b50611459925050506020830183614efe565b6001600160a01b0316634f61f8506114776040850160208601614efe565b6040518263ffffffff1660e01b81526004016114939190614e90565b600060405180830381600087803b1580156114ad57600080fd5b505af11580156114c1573d6000803e3d6000fd5b506114d6925050506060830160408401614efe565b606a80546001600160a01b0319166001600160a01b03929092169190911790556115066080830160608401614efe565b606c80546001600160a01b0319166001600160a01b03929092169190911790556115336020830183614efe565b6001600160a01b031663cee3d7286115516080850160608601614efe565b60016040518363ffffffff1660e01b81526004016115709291906154aa565b600060405180830381600087803b15801561158a57600080fd5b505af115801561159e573d6000803e3d6000fd5b506115b39250505060a0830160808401614efe565b606d80546001600160a01b0319166001600160a01b03928316179055606b541663ae60bd136115e860a0850160808601614efe565b6040518263ffffffff1660e01b81526004016116049190614e90565b602060405180830381865afa158015611621573d6000803e3d6000fd5b505050506040513d601f19601f8201168201806040525081019061164591906154c5565b61174e576116566020830183614efe565b6001600160a01b03166347fb24c561167460a0850160808601614efe565b60016040518363ffffffff1660e01b81526004016116939291906154aa565b600060405180830381600087803b1580156116ad57600080fd5b505af11580156116c1573d6000803e3d6000fd5b506116d69250505060a0830160808401614efe565b6001600160a01b0316631ccfc61d60c08501356116f660e08701876154e2565b876103c001356040518563ffffffff1660e01b815260040161171b9493929190615528565b600060405180830381600087803b15801561173557600080fd5b505af1158015611749573d6000803e3d6000fd5b505050505b61175e6040830160208401614efe565b6001600160a01b0316637fa3a40e6040518163ffffffff1660e01b8152600401602060405180830381865afa15801561179b573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906117bf9190615568565b600003611860576117d66040830160208401614efe565b60405163e0bc972960e01b815260006004820181905260c0602483015260c4820181905260016044830181905260648301829052608483019190915260a48201526001600160a01b03919091169063e0bc97299060e401600060405180830381600087803b15801561184757600080fd5b505af115801561185b573d6000803e3d6000fd5b505050505b61187261012083016101008401614efe565b606e80546001600160a01b0319166001600160a01b03929092169190911790556118a260c0830160a08401614efe565b606980546001600160a01b0319166001600160a01b03929092169190911790556118d461014083016101208401614efe565b607d80546001600160a01b0319166001600160a01b039290921691909117905561190160208401846151db565b606680546001600160401b0319166001600160401b039290921691909117905560c083013560655560408301356067556060830135606855610100830135607155611954610140840161012085016151db565b606680546001600160401b0392909216600160401b02600160401b600160801b0319909216919091179055611991610360840161034085016151db565b606980546001600160401b0392909216600160a01b0267ffffffffffffffff60a01b1990921691909117905560006119cf60c0850160a08601614efe565b6001600160a01b0316036119f55760405162461bcd60e51b8152600401610e8c90615581565b611a0560c0840160a08501614efe565b606f80546001600160a01b0319166001600160a01b0392909216919091179055611a356040840160208501614efe565b607080546001600160a01b0319166001600160a01b0392909216919091179055611a6761032084016103008501614efe565b607b80546001600160a01b039290921661010002610100600160a81b031990921691909117905560008080611ae681611ab1611aac368a90038a016102408b016156ca565b613507565b604080516020808201949094528082019290925260608083018790528151808403909101815260809092019052805191012090565b6068546067546069546066549394507f11f1efd0825aa3c737ce7a3831438f918cc83545afbed69e69fddee7e6fd581193600093611b4593600193611b40936001600160a01b03909116906001600160401b031688613537565b61359e565b9050611b5181846135d5565b611b59614db2565b611b6c368a90038a016102408b016156ca565b60408083019190915260685460675460695460665493518a9489947f696f7b9b169d9a1fff13668d9a4797e1db36c4adbb654ae44068c489081ecf2d94611bd09489948e948d9493926001600160a01b0316916001600160401b03909116906157c4565b60405180910390a37f000000000000000000000000000000000000000000000000000000000000000015611c715760646001600160a01b031663a3b1b31d6040518163ffffffff1660e01b8152600401602060405180830381865afa158015611c3d573d6000803e3d6000fd5b505050506040513d601f19601f82011682018060405250810190611c619190615568565b6000858152607c60205260409020555b6040805160608b0135815260c08b013560208201527ffc1b83c11d99d08a938e0b82a0bd45f822f71ff5abf23f999c93c4533d752464910160405180910390a15050505050508015611cfd576000805461ff0019169055604051600181527f7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb38474024989060200160405180910390a15b505050565b6067548210611d4e5760405162461bcd60e51b8152602060048201526018602482015277109054d157d4d51052d157d393d517d11150d4915054d15160421b6044820152606401610e8c565b607b5460ff1615611daf5760405162461bcd60e51b815260206004820152602560248201527f44454352454153455f4f4e4c595f464f525f5045524d495353494f4e45445f436044820152644841494e5360d81b6064820152608401610e8c565b606854606754606954606654600093611de193909290916001600160a01b03909116906001600160401b031686613537565b9050600080611def60765490565b905060005b816001600160401b0316816001600160401b03161015611f37576000611e1c6104f98361240c565b90506000611e2982612f3f565b905060018154600160c81b900460ff166002811115611e4a57611e4a615282565b03611ed65785816001015414611e985760405162461bcd60e51b815260206004820152601360248201527208ab0a092a48a88be869e9c8c928ebe9082a69606b1b6044820152606401610e8c565b606854606954606654611ec392918b916001600160a01b03909116906001600160401b03168b613537565b600182015584611ed2816158b0565b9550505b6001851115611f225760405162461bcd60e51b8152602060048201526018602482015277544f4f5f4d414e595f50454e44494e475f5354414b45525360401b6044820152606401610e8c565b50508080611f2f906158c9565b915050611df4565b5081600114611f885760405162461bcd60e51b815260206004820152601d60248201527f50454e44494e475f415353455254494f4e5f4e4f545f555044415445440000006044820152606401610e8c565b60678590556040518581527f54404e5f5326112dad416747228f2fcd704e702c56bf0673ce7e531108e07c1b9060200160405180910390a15050505050565b606b546040516347fb24c560e01b81526001600160a01b03909116906347fb24c590611ff990859085906004016154aa565b600060405180830381600087803b15801561201357600080fd5b505af1158015612027573d6000803e3d6000fd5b505050507fce7e7eac3fe4e3d77ad155523b4ddb4446965e38cbc7c8a484bb82dc817637ef828260405161205c9291906154aa565b60405180910390a15050565b6001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001630036120b05760405162461bcd60e51b8152600401610e8c90615412565b7f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03166120e2613022565b6001600160a01b0316146121085760405162461bcd60e51b8152600401610e8c9061545e565b610e408282600161338d565b606b546040516304f61f8560e41b81526001600160a01b0390911690634f61f85090612144908490600401614e90565b600060405180830381600087803b15801561215e57600080fd5b505af1158015612172573d6000803e3d6000fd5b505050507f82740fc8dc15b355f3eb60cd600d43cd104e6906458cccd4cb51bcd1384c0c3481604051610f5c9190614e90565b6000306001600160a01b037f000000000000000000000000000000000000000000000000000000000000000016146122405760405162461bcd60e51b815260206004820152603860248201527f555550535570677261646561626c653a206d757374206e6f742062652063616c6044820152771b1959081d1a1c9bdd59da0819195b1959d85d1958d85b1b60421b6064820152608401610e8c565b50600080516020615cbe83398151915290565b606a80546001600160a01b0319166001600160a01b0383161790556040517f9cf43f86b7edba7593cadbd304522caa8a94db8ec03e204762b19c6955f2c34590610f5c908390614e90565b606c546001600160a01b03908116908216036122e95760405162461bcd60e51b815260206004820152600a602482015269086aaa4be9eaaa8849eb60b31b6044820152606401610e8c565b606b546040516319dc7ae560e31b81526001600160a01b039091169063cee3d7289061231c9084906000906004016154aa565b600060405180830381600087803b15801561233657600080fd5b505af115801561234a573d6000803e3d6000fd5b505050507ffe29ae11ccc2c860bf49dbf67ca96fa1db99cb935b0a7c02e3fad38ea80d6c2581604051610f5c9190614e90565b600061238882612f3f565b54600160401b90046001600160401b031692915050565b6123a7613283565b6123b3848484846136a3565b60405184907f0ef6ac64bd6b0fa95ed37aa19a1b16613fb89e2269c92639a9d516a64fea493890600090a250505050565b6001600160a01b0316600090815260776020526040902060020154600160401b900460ff1690565b60006076826001600160401b03168154811061242a5761242a6158ef565b6000918252602090912001546001600160a01b031692915050565b61244d613283565b8061246a5760405162461bcd60e51b8152600401610e8c90615905565b60005b818110156124e8576124a483838381811061248a5761248a6158ef565b905060200201602081019061249f9190614efe565b613853565b6124d58383838181106124b9576124b96158ef565b90506020020160208101906124ce9190614efe565b600061390e565b50806124e0816158b0565b91505061246d565b507f53e7f63f13f0c1bf266cf49783f9c98757c2adbe729a1358bc92635b2b4d7352828260405161205c929190615973565b610e286139fc565b61252a614e1c565b61253382612f3f565b6040805160c08101825282546001600160401b038082168352600160401b820481166020840152600160801b8204169282019290925260ff600160c01b83048116151560608301529092916080840191600160c81b90910416600281111561259d5761259d615282565b60028111156125ae576125ae615282565b81526020016001820154815250509050919050565b60688190556040518181527f7c4db9e8738aa15b72d17ae77a824047a59f8657e14b5a5a75cb6d08213a1db790602001610f5c565b60675481116126445760405162461bcd60e51b8152602060048201526018602482015277109054d157d4d51052d157d393d517d25390d4915054d15160421b6044820152606401610e8c565b60678190556040518181527f54404e5f5326112dad416747228f2fcd704e702c56bf0673ce7e531108e07c1b90602001610f5c565b60718190556040518181527f238dc443e1da4236615831e66e5dd5ed97848f0eec72bcb57efa87438fca687390602001610f5c565b6001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001630036126f65760405162461bcd60e51b8152600401610e8c90615412565b7f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316612728613022565b6001600160a01b03161461274e5760405162461bcd60e51b8152600401610e8c9061545e565b610e4082826001613043565b612762613283565b61110d828483613a39565b607b805460ff19168215159081179091556040519081527f016436ae56a1958a8efa3965e4839a8a90009e0a225fd19fe89b701c99f3e6e990602001610f5c565b826127cb5760405162461bcd60e51b8152600401610e8c90615905565b8281146128095760405162461bcd60e51b815260206004820152600c60248201526b0aea49e9c8ebe988a9c8ea8960a31b6044820152606401610e8c565b60005b838110156128be57828282818110612826576128266158ef565b905060200201602081019061283b91906152ff565b1561287857612872858583818110612855576128556158ef565b905060200201602081019061286a9190614efe565b607290613c36565b506128ac565b6128aa85858381811061288d5761288d6158ef565b90506020020160208101906128a29190614efe565b607290613c4b565b505b806128b6816158b0565b91505061280c565b507f0d9690f97165f35991ae60d2a97e04aff472c08729722a9236ff1bc8b9ba90c0848484846040516128f49493929190615987565b60405180910390a150505050565b606980546001600160a01b0319166001600160a01b0383161790556040517fe86d63ef871123954e3c79261a2ad29d42552412045093f9e7f3ba09a459874290610f5c908390614e90565b60606129596072613c60565b905090565b6001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001630036129a65760405162461bcd60e51b8152600401610e8c90615412565b7f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03166129d8613022565b6001600160a01b0316146129fe5760405162461bcd60e51b8152600401610e8c9061545e565b607d546001600160a01b031615612a4f5760405162461bcd60e51b815260206004820152601560248201527413515310d3d3919251d7d053149150511657d4d155605a1b6044820152606401610e8c565b607d80546001600160a01b0319166001600160a01b03838116918217909255606b54604080516373c6754960e11b81529051919093169263e78cea929160048083019260209291908290030181865afa158015612ab0573d6000803e3d6000fd5b505050506040513d601f19601f82011682018060405250810190612ad491906159e5565b6001600160a01b031614610f095760405162461bcd60e51b815260206004820152601a60248201527909a8a98869e9c8c928ebe84a492888e8abe9c9ea8be9a82a886960331b6044820152606401610e8c565b6000816001600160401b031611612b795760405162461bcd60e51b81526020600482015260166024820152751253959053125117d0d3d39192549357d411549253d160521b6044820152606401610e8c565b606680546001600160401b0319166001600160401b0383161790556040517fa65727a75a71361b541984b5db16e2bd4a6a013f072fe8bb097eafd3844b769790610f5c908390614f34565b610e4081612bd184612f3f565b60010154613c6d565b612bf382612bed368690038601866156ca565b83613374565b8414612c3a5760405162461bcd60e51b81526020600482015260166024820152750929cac82989288be82a6a68aa4a8929e9cbe9082a6960531b6044820152606401610e8c565b50505050565b60006001612c4d83612f3f565b54600160c81b900460ff166002811115612c6957612c69615282565b1492915050565b606b546040805163ee35f32760e01b815290516000926001600160a01b03169163ee35f3279160048083019260209291908290030181865afa158015612cba573d6000803e3d6000fd5b505050506040513d601f19601f8201168201806040525081019061295991906159e5565b60668054600160401b600160801b031916600160401b6001600160401b038416021790556040517f43f7dc42145cd896e425c1ba47e44ad7fac3214c8993455b88ea382f68a5ed3390610f5c908390614f34565b6000610ffe607283613ca1565b6001600160a01b038116612d655760405162461bcd60e51b8152600401610e8c90615581565b606f80546001600160a01b0319166001600160a01b0383161790556040517f0b0f78bec1daf434a03f0d26fd75936a5391ef694a7ce32a964a316f40b530dd90610f5c908390614e90565b606c80546001600160a01b0319166001600160a01b0383811691909117909155606b546040516319dc7ae560e31b815291169063cee3d72890612dfa9084906001906004016154aa565b600060405180830381600087803b158015612e1457600080fd5b505af1158015612e28573d6000803e3d6000fd5b505050507f0bff4fc5e4cd8fc762bca2b6ff29e3b73a463474097b3f1e972ed2a167b534a781604051610f5c9190614e90565b60408051600481526024810182526020810180516001600160e01b03166302881c7960e11b179052905160009182918291606491612e999190615a26565b600060405180830381855afa9150503d8060008114612ed4576040519150601f19603f3d011682016040523d82523d6000602084013e612ed9565b606091505b5091509150818015612eec575080516020145b9250505090565b612efb613283565b6033805460ff191690557f5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa335b604051612f359190614e90565b60405180910390a1565b600081612f8c5760405162461bcd60e51b815260206004820152601b60248201527a415353455254494f4e5f49445f43414e4e4f545f42455f5a45524f60281b6044820152606401610e8c565b50600090815260756020526040902090565b612fdd82356020840135612fb86060860160408701614efe565b612fc860808701606088016151db565b612fd860a08801608089016151db565b613cc3565b8114610e405760405162461bcd60e51b81526020600482015260146024820152730869e9c8c928ebe9082a690be9a92a69a82a886960631b6044820152606401610e8c565b6000600080516020615cbe8339815191525b546001600160a01b0316919050565b7f49bd798cd84788856140a4cd5030756b4d08a9e4d55db725ec195f232d262a895460ff161561307657611cfd83613d12565b826001600160a01b03166352d1902d6040518163ffffffff1660e01b8152600401602060405180830381865afa9250505080156130d0575060408051601f3d908101601f191682019092526130cd91810190615568565b60015b61313d5760405162461bcd60e51b815260206004820152603860248201527f45524331393637557067726164653a206e6577207365636f6e6461727920696d604482015277706c656d656e746174696f6e206973206e6f74205555505360401b6064820152608401610e8c565b7f2b1dbce74324248c222f0ec2d5ed7bd323cfc425b336f0253c5ccfda7265546d81146131c85760405162461bcd60e51b815260206004820152603360248201527f45524331393637557067726164653a20756e737570706f72746564207365636f6044820152721b99185c9e481c1c9bde1a58589b1955555251606a1b6064820152608401610e8c565b50611cfd838383613dcb565b7f7e644d79422f17c01e4894b5f4f588d331ebfa28653d42ae832dc59e38c9798f6131fd613df0565b604080516001600160a01b03928316815291841660208301520160405180910390a1610f0981613e18565b60008160800151600281111561324057613240615282565b03610f095760405162461bcd60e51b81526020600482015260136024820152721054d4d154951253d397d393d517d1561254d5606a1b6044820152606401610e8c565b60335460ff16610e285760405162461bcd60e51b815260206004820152601460248201527314185d5cd8589b194e881b9bdd081c185d5cd95960621b6044820152606401610e8c565b6000806132df60408601612bd186612f3f565b6000806132fc60e088016101a08901888a3560208c01358a613ea4565b606854606754606954606654604051979b509599509397509195508a9489947f696f7b9b169d9a1fff13668d9a4797e1db36c4adbb654ae44068c489081ecf2d94613362948f948b948b9491936001600160a01b0316916001600160401b031690615aaa565b60405180910390a35050935093915050565b600061338384611ab185613507565b90505b9392505050565b7f4910fdfa16fed3260ed0e7147f7cc6da11a60208b5b9406d12a635614ffd91435460ff16156133c057611cfd8361451a565b826001600160a01b03166352d1902d6040518163ffffffff1660e01b8152600401602060405180830381865afa92505050801561341a575060408051601f3d908101601f1916820190925261341791810190615568565b60015b61347d5760405162461bcd60e51b815260206004820152602e60248201527f45524331393637557067726164653a206e657720696d706c656d656e7461746960448201526d6f6e206973206e6f74205555505360901b6064820152608401610e8c565b600080516020615cbe83398151915281146134ec5760405162461bcd60e51b815260206004820152602960248201527f45524331393637557067726164653a20756e737570706f727465642070726f786044820152681a58589b195555525160ba1b6064820152608401610e8c565b50611cfd83838361459a565b6001600160a01b03163b151590565b60008160405160200161351a9190615b36565b604051602081830303815290604052805190602001209050919050565b6040805160208101879052908101859052606084811b6001600160601b0319169082015260c083901b6001600160c01b0319166074820152607c8101829052600090609c015b60405160208183030381529060405280519060200120905095945050505050565b6135a6614e1c565b6135ae614e1c565b6001600160401b034316604082015292151560608401525060a08201526001608082015290565b6135dd6145a3565b6002608083018190525060008181526075602090815260409182902084518154928601519386015160608701511515600160c01b0260ff60c01b196001600160401b03928316600160801b0216600160801b600160c81b0319968316600160401b026001600160801b03199096169290931691909117939093179390931692909217178082556080840151849291829060ff60c81b1916600160c81b83600281111561368b5761368b615282565b021790555060a0919091015160019091015560745550565b60006136ae85612f3f565b905060018154600160c81b900460ff1660028111156136cf576136cf615282565b1461370a5760405162461bcd60e51b815260206004820152600b60248201526a4e4f545f50454e44494e4760a81b6044820152606401610e8c565b6137238461371d368690038601866156ca565b84613374565b85146137605760405162461bcd60e51b815260206004820152600c60248201526b434f4e4649524d5f4441544160a01b6044820152606401610e8c565b600061377961377436869003860186615b44565b6145d2565b9050600061379461378f36879003870187615b44565b6145e4565b606c54604051630502677360e51b815260048101839052602481018590529192506001600160a01b03169063a04cee6090604401600060405180830381600087803b1580156137e257600080fd5b505af11580156137f6573d6000803e3d6000fd5b505050607488905550825460ff60c81b1916600160c91b1783556040805183815260208101839052815189927ffc42829b29c259a7370ab56c8f69fce23b5f351a9ce151da453281993ec0090c928290030190a250505050505050565b61385c816123e4565b6138955760405162461bcd60e51b815260206004820152600a6024820152691393d517d4d51052d15160b21b6044820152606401610e8c565b60006138a0826110c0565b905060006138ad60745490565b821490506000806138bd84612f3f565b546001600160401b031611905081806138d35750805b612c3a5760405162461bcd60e51b815260206004820152600c60248201526b5354414b455f41435449564560a01b6044820152606401610e8c565b6001600160a01b0380831660009081526077602052604081206002810154815492939192600160481b90910490911690808511156139815760405162461bcd60e51b815260206004820152601060248201526f544f4f5f4c4954544c455f5354414b4560801b6044820152606401610e8c565b600061398d8683615b60565b868555905061399c83826145f0565b826001600160a01b0316876001600160a01b03167fd957cf2340073335d256f72a9ef89cf1a43c31143341a6a53575ef33e987beb884896040516139ea929190918252602082015260400190565b60405180910390a39695505050505050565b613a04614695565b6033805460ff191660011790557f62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258612f283390565b600080613a4c60408601610e3786612f3f565b6000613a75613a6160e0880160c089016151db565b6101a08801906001600160401b03166146db565b90506000811315613ab85760405162461bcd60e51b815260206004820152600d60248201526c24a72127ac2faa27a7afa320a960991b6044820152606401610e8c565b606b60009054906101000a90046001600160a01b03166001600160a01b03166284120c6040518163ffffffff1660e01b8152600401602060405180830381865afa158015613b0a573d6000803e3d6000fd5b505050506040513d601f19601f82011682018060405250810190613b2e9190615568565b613b3e60e0880160c089016151db565b6001600160401b03161115613b8b5760405162461bcd60e51b815260206004820152601360248201527212539093d617d393d517d413d4155310551151606a1b6044820152606401610e8c565b600080613ba860e089016101a08a01898b3560208d01358b613ea4565b8094508195508297508398505050505086857fb59d3830618879267e8336eefb56e7a24ea84e444d5472721e556ee7ec6729ec8a8585606854606754606960009054906101000a90046001600160a01b0316606660009054906101000a90046001600160401b0316604051613c239796959493929190615b73565b60405180910390a3505050935093915050565b6000613386836001600160a01b038416614765565b6000613386836001600160a01b0384166147b4565b606060006133868361489d565b612fdd82356020840135613c876060860160408701614efe565b613c9760808701606088016151db565b8660800135613537565b6001600160a01b03811660009081526001830160205260408120541515613386565b6040805160208101879052908101859052606084811b6001600160601b0319169082015260c083811b6001600160c01b031990811660748401529083901b16607c82015260009060840161357d565b613d1b816134f8565b613d875760405162461bcd60e51b815260206004820152603760248201527f455243313936373a206e6577207365636f6e6461727920696d706c656d656e74604482015276185d1a5bdb881a5cc81b9bdd08184818dbdb9d1c9858dd604a1b6064820152608401610e8c565b807f2b1dbce74324248c222f0ec2d5ed7bd323cfc425b336f0253c5ccfda7265546d5b80546001600160a01b0319166001600160a01b039290921691909117905550565b613dd4836148f9565b600082511180613de15750805b15611cfd57612c3a8383614939565b60007fb53127684a568b3173ae13b9f8a6016e243e63b6e8ee1178d6a717850b5d6103613034565b6001600160a01b038116613e7d5760405162461bcd60e51b815260206004820152602660248201527f455243313936373a206e65772061646d696e20697320746865207a65726f206160448201526564647265737360d01b6064820152608401610e8c565b807fb53127684a568b3173ae13b9f8a6016e243e63b6e8ee1178d6a717850b5d6103613daa565b60008080806004613ebb60a08b0160808c01615bfb565b6004811115613ecc57613ecc615282565b1480613ef857506001613ee560a08b0160808c01615bfb565b6004811115613ef657613ef6615282565b145b80613f2357506002613f1060a08b0160808c01615bfb565b6004811115613f2157613f21615282565b145b613f625760405162461bcd60e51b815260206004820152601060248201526f4241445f41465445525f53544154555360801b6044820152606401610e8c565b87613f7c88613f76368e90038e018e6156ca565b89613374565b14613fc05760405162461bcd60e51b8152602060048201526014602482015273494e56414c49445f4245464f52455f535441544560601b6044820152606401610e8c565b6004613fd260a08c0160808d01615bfb565b6004811115613fe357613fe3615282565b148061400f57506001613ffc60a08c0160808d01615bfb565b600481111561400d5761400d615282565b145b61404d5760405162461bcd60e51b815260206004820152600f60248201526e4241445f505245565f53544154555360881b6044820152606401610e8c565b600061405889612f3f565b9050898b6000614068838361495e565b12156140a85760405162461bcd60e51b815260206004820152600f60248201526e494e424f585f4241434b574152445360881b6044820152606401610e8c565b60046140ba60a08e0160808f01615bfb565b60048111156140cb576140cb615282565b03614123576001955060006140e0838361495e565b136141235760405162461bcd60e51b815260206004820152601360248201527213d59154919313d5d7d4d510539114d5125313606a1b6044820152606401610e8c565b606b54604080516221048360e21b815290516000926001600160a01b0316916284120c9160048083019260209291908290030181865afa15801561416b573d6000803e3d6000fd5b505050506040513d601f19601f8201168201806040525081019061418f9190615568565b9050600061419d84836146db565b13156141dc5760405162461bcd60e51b815260206004820152600e60248201526d12539093d617d41054d517d1539160921b6044820152606401610e8c565b60006141f56141f036869003860186615b44565b614a5e565b6001600160401b0316905080600003614211576000965061428f565b606b546001600160a01b03166316bf557961422d600184615b60565b6040518263ffffffff1660e01b815260040161424b91815260200190565b602060405180830381865afa158015614268573d6000803e3d6000fd5b505050506040513d601f19601f8201168201806040525081019061428c9190615568565b96505b505050506142ae898b8036038101906142a891906156ca565b85613374565b9450858514806142bc575085155b6143045760405162461bcd60e51b81526020600482015260196024820152780aa9c8ab0a08a86a88a88be82a6a68aa4a8929e9cbe9082a69603b1b6044820152606401610e8c565b600061430f86612f3f565b54600160c81b900460ff16600281111561432b5761432b615282565b146143695760405162461bcd60e51b815260206004820152600e60248201526d20a9a9a2a92a24a7a72fa9a2a2a760911b6044820152606401610e8c565b614371614a6c565b81546068546067546069546066549496506000946143b1946001600160401b039081161594611b4094909390926001600160a01b03909116911689613537565b90506143bc82614b8d565b60008681526075602090815260409182902083518154928501519385015160608601511515600160c01b0260ff60c01b196001600160401b03928316600160801b0216600160801b600160c81b0319968316600160401b026001600160801b03199096169290931691909117939093179390931692909217178082556080830151839291829060ff60c81b1916600160c81b83600281111561446057614460615282565b021790555060a082015181600101559050507f00000000000000000000000000000000000000000000000000000000000000001561450b5760646001600160a01b031663a3b1b31d6040518163ffffffff1660e01b8152600401602060405180830381865afa1580156144d7573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906144fb9190615568565b6000878152607c60205260409020555b50509650965096509692505050565b614523816134f8565b6145855760405162461bcd60e51b815260206004820152602d60248201527f455243313936373a206e657720696d706c656d656e746174696f6e206973206e60448201526c1bdd08184818dbdb9d1c9858dd609a1b6064820152608401610e8c565b80600080516020615cbe833981519152613daa565b613dd483614bf7565b600054610100900460ff166145ca5760405162461bcd60e51b8152600401610e8c90615c16565b610e28614c37565b8051600090815b602002015192915050565b805160009060016145d9565b6001600160a01b038216600090815260786020526040812054906146148383615c61565b6001600160a01b0385166000908152607860205260408120829055607980549293508592909190614646908490615c61565b909155505060408051838152602081018390526001600160a01b038616917fa740af14c56e4e04a617b1de1eb20de73270decbaaead14f142aabf3038e5ae2910160405180910390a250505050565b60335460ff1615610e285760405162461bcd60e51b815260206004820152601060248201526f14185d5cd8589b194e881c185d5cd95960821b6044820152606401610e8c565b6000806146f06141f036869003860186615b44565b905082816001600160401b0316101561470e57600019915050610ffe565b82816001600160401b03161115614729576001915050610ffe565b600061474261473d36879003870187615b44565b614c6a565b6001600160401b0316111561475b576001915050610ffe565b6000915050610ffe565b60008181526001830160205260408120546147ac57508154600181810184556000848152602080822090930184905584548482528286019093526040902091909155610ffe565b506000610ffe565b6000818152600183016020526040812054801561475b5760006147d8600183615b60565b85549091506000906147ec90600190615b60565b905081811461485157600086600001828154811061480c5761480c6158ef565b906000526020600020015490508087600001848154811061482f5761482f6158ef565b6000918252602080832090910192909255918252600188019052604090208390555b855486908061486257614862615c74565b600190038181906000526020600020016000905590558560010160008681526020019081526020016000206000905560019350505050610ffe565b6060816000018054806020026020016040519081016040528092919081815260200182805480156148ed57602002820191906000526020600020905b8154815260200190600101908083116148d9575b50505050509050919050565b61490281613d12565b6040516001600160a01b038216907ff7eed2a7fabbf1bec8d55ed5e785cc76622376dde5df4ff15470551e030b813490600090a250565b60606133868383604051806060016040528060278152602001615cde60279139614c79565b6000806149736141f036869003860186615b44565b905060006149896141f036869003860186615b44565b9050806001600160401b0316826001600160401b031610156149b15760001992505050610ffe565b806001600160401b0316826001600160401b031611156149d657600192505050610ffe565b60006149ea61473d36889003880188615b44565b90506000614a0061473d36889003880188615b44565b9050806001600160401b0316826001600160401b03161015614a2a57600019945050505050610ffe565b806001600160401b0316826001600160401b03161115614a51576001945050505050610ffe565b6000945050505050610ffe565b6020810151600090816145d9565b60007f000000000000000000000000000000000000000000000000000000000000000015614b7c57600060649050806001600160a01b0316632b407a826001836001600160a01b031663a3b1b31d6040518163ffffffff1660e01b8152600401602060405180830381865afa158015614ae9573d6000803e3d6000fd5b505050506040513d601f19601f82011682018060405250810190614b0d9190615568565b614b179190615b60565b6040518263ffffffff1660e01b8152600401614b3591815260200190565b602060405180830381865afa158015614b52573d6000803e3d6000fd5b505050506040513d601f19601f82011682018060405250810190614b769190615568565b91505090565b614b87600143615b60565b40905090565b80546001600160401b0316600003614bba5780546001600160401b031916436001600160401b0316179055565b8054600160401b90046001600160401b0316600003610f09578054600160401b600160801b031916600160401b436001600160401b031602179055565b614c008161451a565b6040516001600160a01b038216907fbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b90600090a250565b600054610100900460ff16614c5e5760405162461bcd60e51b8152600401610e8c90615c16565b6033805460ff19169055565b602081015160009060016145d9565b6060614c84846134f8565b614cdf5760405162461bcd60e51b815260206004820152602660248201527f416464726573733a2064656c65676174652063616c6c20746f206e6f6e2d636f6044820152651b9d1c9858dd60d21b6064820152608401610e8c565b600080856001600160a01b031685604051614cfa9190615a26565b600060405180830381855af49150503d8060008114614d35576040519150601f19603f3d011682016040523d82523d6000602084013e614d3a565b606091505b5091509150614d4a828286614d54565b9695505050505050565b60608315614d63575081613386565b825115614d735782518084602001fd5b8160405162461bcd60e51b8152600401610e8c9190615c8a565b6040518060400160405280614da0614e53565b8152602001614dad614e53565b905290565b6040518060600160405280614e02604080516060808201835260008083526020808401829052845160a0810186528281529081018290528085018290529182018190526080820152909182015290565b8152602001614e0f614e71565b8152602001614dad614e71565b6040805160c081018252600080825260208201819052918101829052606081018290529060808201905b8152600060209091015290565b60405180604001604052806002906020820280368337509192915050565b6040518060600160405280614e84614d8d565b81526020016000614e46565b6001600160a01b0391909116815260200190565b600060a08284031215614eb657600080fd5b50919050565b60008060c08385031215614ecf57600080fd5b82359150614ee08460208501614ea4565b90509250929050565b6001600160a01b0381168114610f0957600080fd5b600060208284031215614f1057600080fd5b813561338681614ee9565b600060208284031215614f2d57600080fd5b5035919050565b6001600160401b0391909116815260200190565b60006102608284031215614eb657600080fd5b60008060006102a08486031215614f7157600080fd5b83359250614f828560208601614f48565b915061028084013590509250925092565b600080828403610160811215614fa857600080fd5b83356001600160401b03811115614fbe57600080fd5b84016103e08187031215614fd157600080fd5b9250610140601f1982011215614fe657600080fd5b506020830190509250929050565b6000806040838503121561500757600080fd5b50508035926020909101359150565b8015158114610f0957600080fd5b6000806040838503121561503757600080fd5b823561504281614ee9565b9150602083013561505281615016565b809150509250929050565b634e487b7160e01b600052604160045260246000fd5b604080519081016001600160401b03811182821017156150955761509561505d565b60405290565b604051601f8201601f191681016001600160401b03811182821017156150c3576150c361505d565b604052919050565b600080604083850312156150de57600080fd5b82356150e981614ee9565b91506020838101356001600160401b038082111561510657600080fd5b818601915086601f83011261511a57600080fd5b81358181111561512c5761512c61505d565b61513e601f8201601f1916850161509b565b9150808252878482850101111561515457600080fd5b80848401858401376000848284010152508093505050509250929050565b600060c08284031215614eb657600080fd5b600080600080610120858703121561519b57600080fd5b84359350602085013592506151b38660408701615172565b939692955092936101000135925050565b80356001600160401b03811681146110bb57600080fd5b6000602082840312156151ed57600080fd5b613386826151c4565b60008083601f84011261520857600080fd5b5081356001600160401b0381111561521f57600080fd5b6020830191508360208260051b850101111561523a57600080fd5b9250929050565b6000806020838503121561525457600080fd5b82356001600160401b0381111561526a57600080fd5b615276858286016151f6565b90969095509350505050565b634e487b7160e01b600052602160045260246000fd5b600060c0820190506001600160401b03808451168352806020850151166020840152806040850151166040840152506060830151151560608301526080830151600381106152e8576152e8615282565b8060808401525060a083015160a083015292915050565b60006020828403121561531157600080fd5b813561338681615016565b6000806000806040858703121561533257600080fd5b84356001600160401b038082111561534957600080fd5b615355888389016151f6565b9096509450602087013591508082111561536e57600080fd5b5061537b878288016151f6565b95989497509550505050565b6020808252825182820181905260009190848201906040850190845b818110156153c85783516001600160a01b0316835292840192918401916001016153a3565b50909695505050505050565b60008060008061012085870312156153eb57600080fd5b843593506153fc8660208701615172565b939693955050505060e082013591610100013590565b6020808252602c908201527f46756e6374696f6e206d7573742062652063616c6c6564207468726f7567682060408201526b19195b1959d85d1958d85b1b60a21b606082015260800190565b6020808252602c908201527f46756e6374696f6e206d7573742062652063616c6c6564207468726f7567682060408201526b6163746976652070726f787960a01b606082015260800190565b6001600160a01b039290921682521515602082015260400190565b6000602082840312156154d757600080fd5b815161338681615016565b6000808335601e198436030181126154f957600080fd5b8301803591506001600160401b0382111561551357600080fd5b60200191503681900382131561523a57600080fd5b848152606060208201528260608201528284608083013760006080848301015260006080601f19601f860116830101905082604083015295945050505050565b60006020828403121561557a57600080fd5b5051919050565b60208082526010908201526f0494e56414c49445f455343524f575f360841b604082015260600190565b600082601f8301126155bc57600080fd5b604051604081018181106001600160401b03821117156155de576155de61505d565b80604052508060408401858111156155f557600080fd5b845b8181101561561657615608816151c4565b8352602092830192016155f7565b509195945050505050565b60006080828403121561563357600080fd5b604051604081018181106001600160401b03821117156156555761565561505d565b604052905080601f8301841361566a57600080fd5b615672615073565b80604085018681111561568457600080fd5b855b8181101561569e578035845260209384019301615686565b508184526156ac87826155ab565b60208501525050505092915050565b8035600581106110bb57600080fd5b600060c082840312156156dc57600080fd5b604051606081018181106001600160401b03821117156156fe576156fe61505d565b60405261570b8484615621565b8152615719608084016156bb565b602082015260a09290920135604083015250919050565b6005811061574057615740615282565b9052565b805180518360005b600281101561576b57825182526020928301929091019060010161574c565b505050602090810151906040840160005b60028110156157a25783516001600160401b03168252928201929082019060010161577c565b505082015190506157b66080840182615730565b506040015160a09190910152565b6000610320820190508851805183526020810151602084015260408101519050805160408401526020810151606084015260018060a01b0360408201511660808401526001600160401b0360608201511660a0840152608081015160c084015250602089015161583760e0840182615744565b50604089015161584b6101a0840182615744565b508761026083015286610280830152856102a0830152846102c083015261587e6102e08301856001600160a01b03169052565b6001600160401b03831661030083015298975050505050505050565b634e487b7160e01b600052601160045260246000fd5b6000600182016158c2576158c261589a565b5060010190565b60006001600160401b038083168181036158e5576158e561589a565b6001019392505050565b634e487b7160e01b600052603260045260246000fd5b6020808252600b908201526a454d5054595f415252415960a81b604082015260600190565b8183526000602080850194508260005b8581101561596857813561594d81614ee9565b6001600160a01b03168752958201959082019060010161593a565b509495945050505050565b60208152600061338360208301848661592a565b60408152600061599b60408301868861592a565b8281036020848101919091528482528591810160005b868110156159d85783356159c481615016565b1515825292820192908201906001016159b1565b5098975050505050505050565b6000602082840312156159f757600080fd5b815161338681614ee9565b60005b83811015615a1d578181015183820152602001615a05565b50506000910152565b60008251615a38818460208701615a02565b9190910192915050565b6040818337604082016040820160005b6002811015615a82576001600160401b03615a6c836151c4565b1683526020928301929190910190600101615a52565b505050615a91608082016156bb565b615a9e6080840182615730565b5060a090810135910152565b600061032082019050883582526020890135602083015260408901356040830152606089013560608301526080890135615ae381614ee9565b6001600160a01b031660808301526001600160401b03615b0560a08b016151c4565b1660a083015260c089013560c0830152615b2560e0830160e08b01615a42565b6101a061584b818401828c01615a42565b60c08101610ffe8284615744565b600060808284031215615b5657600080fd5b6133868383615621565b81810381811115610ffe57610ffe61589a565b600061032082019050883582526020890135602083015260408901356040830152606089013560608301526080890135615bac81614ee9565b6001600160a01b03166080830152615bc660a08a016151c4565b6001600160401b0380821660a085015280615be360c08d016151c4565b1660c08501525050615b2560e0830160e08b01615a42565b600060208284031215615c0d57600080fd5b613386826156bb565b6020808252602b908201527f496e697469616c697a61626c653a20636f6e7472616374206973206e6f74206960408201526a6e697469616c697a696e6760a81b606082015260800190565b80820180821115610ffe57610ffe61589a565b634e487b7160e01b600052603160045260246000fd5b6020815260008251806020840152615ca9816040850160208701615a02565b601f01601f1916919091016040019291505056fe360894a13ba1a3210667c828492db98dca3e2076cc3735a920a3ca505d382bbc416464726573733a206c6f772d6c6576656c2064656c65676174652063616c6c206661696c6564a164736f6c6343000811000a",
}

// RollupAdminLogicTransitionalABI is the input ABI used to generate the binding from.
// Deprecated: Use RollupAdminLogicTransitionalMetaData.ABI instead.
var RollupAdminLogicTransitionalABI = RollupAdminLogicTransitionalMetaData.ABI

// RollupAdminLogicTransitionalBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use RollupAdminLogicTransitionalMetaData.Bin instead.
var RollupAdminLogicTransitionalBin = RollupAdminLogicTransitionalMetaData.Bin

// DeployRollupAdminLogicTransitional deploys a new Ethereum contract, binding an instance of RollupAdminLogicTransitional to it.
func DeployRollupAdminLogicTransitional(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *RollupAdminLogicTransitional, error) {
	parsed, err := RollupAdminLogicTransitionalMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(RollupAdminLogicTransitionalBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &RollupAdminLogicTransitional{RollupAdminLogicTransitionalCaller: RollupAdminLogicTransitionalCaller{contract: contract}, RollupAdminLogicTransitionalTransactor: RollupAdminLogicTransitionalTransactor{contract: contract}, RollupAdminLogicTransitionalFilterer: RollupAdminLogicTransitionalFilterer{contract: contract}}, nil
}

// RollupAdminLogicTransitional is an auto generated Go binding around an Ethereum contract.
type RollupAdminLogicTransitional struct {
	RollupAdminLogicTransitionalCaller     // Read-only binding to the contract
	RollupAdminLogicTransitionalTransactor // Write-only binding to the contract
	RollupAdminLogicTransitionalFilterer   // Log filterer for contract events
}

// RollupAdminLogicTransitionalCaller is an auto generated read-only Go binding around an Ethereum contract.
type RollupAdminLogicTransitionalCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RollupAdminLogicTransitionalTransactor is an auto generated write-only Go binding around an Ethereum contract.
type RollupAdminLogicTransitionalTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RollupAdminLogicTransitionalFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type RollupAdminLogicTransitionalFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RollupAdminLogicTransitionalSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type RollupAdminLogicTransitionalSession struct {
	Contract     *RollupAdminLogicTransitional // Generic contract binding to set the session for
	CallOpts     bind.CallOpts                 // Call options to use throughout this session
	TransactOpts bind.TransactOpts             // Transaction auth options to use throughout this session
}

// RollupAdminLogicTransitionalCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type RollupAdminLogicTransitionalCallerSession struct {
	Contract *RollupAdminLogicTransitionalCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                       // Call options to use throughout this session
}

// RollupAdminLogicTransitionalTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type RollupAdminLogicTransitionalTransactorSession struct {
	Contract     *RollupAdminLogicTransitionalTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                       // Transaction auth options to use throughout this session
}

// RollupAdminLogicTransitionalRaw is an auto generated low-level Go binding around an Ethereum contract.
type RollupAdminLogicTransitionalRaw struct {
	Contract *RollupAdminLogicTransitional // Generic contract binding to access the raw methods on
}

// RollupAdminLogicTransitionalCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type RollupAdminLogicTransitionalCallerRaw struct {
	Contract *RollupAdminLogicTransitionalCaller // Generic read-only contract binding to access the raw methods on
}

// RollupAdminLogicTransitionalTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type RollupAdminLogicTransitionalTransactorRaw struct {
	Contract *RollupAdminLogicTransitionalTransactor // Generic write-only contract binding to access the raw methods on
}

// NewRollupAdminLogicTransitional creates a new instance of RollupAdminLogicTransitional, bound to a specific deployed contract.
func NewRollupAdminLogicTransitional(address common.Address, backend bind.ContractBackend) (*RollupAdminLogicTransitional, error) {
	contract, err := bindRollupAdminLogicTransitional(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitional{RollupAdminLogicTransitionalCaller: RollupAdminLogicTransitionalCaller{contract: contract}, RollupAdminLogicTransitionalTransactor: RollupAdminLogicTransitionalTransactor{contract: contract}, RollupAdminLogicTransitionalFilterer: RollupAdminLogicTransitionalFilterer{contract: contract}}, nil
}

// NewRollupAdminLogicTransitionalCaller creates a new read-only instance of RollupAdminLogicTransitional, bound to a specific deployed contract.
func NewRollupAdminLogicTransitionalCaller(address common.Address, caller bind.ContractCaller) (*RollupAdminLogicTransitionalCaller, error) {
	contract, err := bindRollupAdminLogicTransitional(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitionalCaller{contract: contract}, nil
}

// NewRollupAdminLogicTransitionalTransactor creates a new write-only instance of RollupAdminLogicTransitional, bound to a specific deployed contract.
func NewRollupAdminLogicTransitionalTransactor(address common.Address, transactor bind.ContractTransactor) (*RollupAdminLogicTransitionalTransactor, error) {
	contract, err := bindRollupAdminLogicTransitional(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitionalTransactor{contract: contract}, nil
}

// NewRollupAdminLogicTransitionalFilterer creates a new log filterer instance of RollupAdminLogicTransitional, bound to a specific deployed contract.
func NewRollupAdminLogicTransitionalFilterer(address common.Address, filterer bind.ContractFilterer) (*RollupAdminLogicTransitionalFilterer, error) {
	contract, err := bindRollupAdminLogicTransitional(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitionalFilterer{contract: contract}, nil
}

// bindRollupAdminLogicTransitional binds a generic wrapper to an already deployed contract.
func bindRollupAdminLogicTransitional(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := RollupAdminLogicTransitionalMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _RollupAdminLogicTransitional.Contract.RollupAdminLogicTransitionalCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.RollupAdminLogicTransitionalTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.RollupAdminLogicTransitionalTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _RollupAdminLogicTransitional.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.contract.Transact(opts, method, params...)
}

// StakerMap is a free data retrieval call binding the contract method 0xe8bd4922.
//
// Solidity: function _stakerMap(address ) view returns(uint256 amountStaked, bytes32 latestStakedAssertion, uint64 index, bool isStaked, address withdrawalAddress)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) StakerMap(opts *bind.CallOpts, arg0 common.Address) (struct {
	AmountStaked          *big.Int
	LatestStakedAssertion [32]byte
	Index                 uint64
	IsStaked              bool
	WithdrawalAddress     common.Address
}, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "_stakerMap", arg0)

	outstruct := new(struct {
		AmountStaked          *big.Int
		LatestStakedAssertion [32]byte
		Index                 uint64
		IsStaked              bool
		WithdrawalAddress     common.Address
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.AmountStaked = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.LatestStakedAssertion = *abi.ConvertType(out[1], new([32]byte)).(*[32]byte)
	outstruct.Index = *abi.ConvertType(out[2], new(uint64)).(*uint64)
	outstruct.IsStaked = *abi.ConvertType(out[3], new(bool)).(*bool)
	outstruct.WithdrawalAddress = *abi.ConvertType(out[4], new(common.Address)).(*common.Address)

	return *outstruct, err

}

// StakerMap is a free data retrieval call binding the contract method 0xe8bd4922.
//
// Solidity: function _stakerMap(address ) view returns(uint256 amountStaked, bytes32 latestStakedAssertion, uint64 index, bool isStaked, address withdrawalAddress)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) StakerMap(arg0 common.Address) (struct {
	AmountStaked          *big.Int
	LatestStakedAssertion [32]byte
	Index                 uint64
	IsStaked              bool
	WithdrawalAddress     common.Address
}, error) {
	return _RollupAdminLogicTransitional.Contract.StakerMap(&_RollupAdminLogicTransitional.CallOpts, arg0)
}

// StakerMap is a free data retrieval call binding the contract method 0xe8bd4922.
//
// Solidity: function _stakerMap(address ) view returns(uint256 amountStaked, bytes32 latestStakedAssertion, uint64 index, bool isStaked, address withdrawalAddress)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) StakerMap(arg0 common.Address) (struct {
	AmountStaked          *big.Int
	LatestStakedAssertion [32]byte
	Index                 uint64
	IsStaked              bool
	WithdrawalAddress     common.Address
}, error) {
	return _RollupAdminLogicTransitional.Contract.StakerMap(&_RollupAdminLogicTransitional.CallOpts, arg0)
}

// AmountStaked is a free data retrieval call binding the contract method 0xef40a670.
//
// Solidity: function amountStaked(address staker) view returns(uint256)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) AmountStaked(opts *bind.CallOpts, staker common.Address) (*big.Int, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "amountStaked", staker)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AmountStaked is a free data retrieval call binding the contract method 0xef40a670.
//
// Solidity: function amountStaked(address staker) view returns(uint256)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) AmountStaked(staker common.Address) (*big.Int, error) {
	return _RollupAdminLogicTransitional.Contract.AmountStaked(&_RollupAdminLogicTransitional.CallOpts, staker)
}

// AmountStaked is a free data retrieval call binding the contract method 0xef40a670.
//
// Solidity: function amountStaked(address staker) view returns(uint256)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) AmountStaked(staker common.Address) (*big.Int, error) {
	return _RollupAdminLogicTransitional.Contract.AmountStaked(&_RollupAdminLogicTransitional.CallOpts, staker)
}

// AnyTrustFastConfirmer is a free data retrieval call binding the contract method 0x55840a58.
//
// Solidity: function anyTrustFastConfirmer() view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) AnyTrustFastConfirmer(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "anyTrustFastConfirmer")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AnyTrustFastConfirmer is a free data retrieval call binding the contract method 0x55840a58.
//
// Solidity: function anyTrustFastConfirmer() view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) AnyTrustFastConfirmer() (common.Address, error) {
	return _RollupAdminLogicTransitional.Contract.AnyTrustFastConfirmer(&_RollupAdminLogicTransitional.CallOpts)
}

// AnyTrustFastConfirmer is a free data retrieval call binding the contract method 0x55840a58.
//
// Solidity: function anyTrustFastConfirmer() view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) AnyTrustFastConfirmer() (common.Address, error) {
	return _RollupAdminLogicTransitional.Contract.AnyTrustFastConfirmer(&_RollupAdminLogicTransitional.CallOpts)
}

// BaseStake is a free data retrieval call binding the contract method 0x76e7e23b.
//
// Solidity: function baseStake() view returns(uint256)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) BaseStake(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "baseStake")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BaseStake is a free data retrieval call binding the contract method 0x76e7e23b.
//
// Solidity: function baseStake() view returns(uint256)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) BaseStake() (*big.Int, error) {
	return _RollupAdminLogicTransitional.Contract.BaseStake(&_RollupAdminLogicTransitional.CallOpts)
}

// BaseStake is a free data retrieval call binding the contract method 0x76e7e23b.
//
// Solidity: function baseStake() view returns(uint256)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) BaseStake() (*big.Int, error) {
	return _RollupAdminLogicTransitional.Contract.BaseStake(&_RollupAdminLogicTransitional.CallOpts)
}

// Bridge is a free data retrieval call binding the contract method 0xe78cea92.
//
// Solidity: function bridge() view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) Bridge(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "bridge")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Bridge is a free data retrieval call binding the contract method 0xe78cea92.
//
// Solidity: function bridge() view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) Bridge() (common.Address, error) {
	return _RollupAdminLogicTransitional.Contract.Bridge(&_RollupAdminLogicTransitional.CallOpts)
}

// Bridge is a free data retrieval call binding the contract method 0xe78cea92.
//
// Solidity: function bridge() view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) Bridge() (common.Address, error) {
	return _RollupAdminLogicTransitional.Contract.Bridge(&_RollupAdminLogicTransitional.CallOpts)
}

// ChainId is a free data retrieval call binding the contract method 0x9a8a0592.
//
// Solidity: function chainId() view returns(uint256)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) ChainId(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "chainId")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ChainId is a free data retrieval call binding the contract method 0x9a8a0592.
//
// Solidity: function chainId() view returns(uint256)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) ChainId() (*big.Int, error) {
	return _RollupAdminLogicTransitional.Contract.ChainId(&_RollupAdminLogicTransitional.CallOpts)
}

// ChainId is a free data retrieval call binding the contract method 0x9a8a0592.
//
// Solidity: function chainId() view returns(uint256)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) ChainId() (*big.Int, error) {
	return _RollupAdminLogicTransitional.Contract.ChainId(&_RollupAdminLogicTransitional.CallOpts)
}

// ChallengeGracePeriodBlocks is a free data retrieval call binding the contract method 0x3be680ea.
//
// Solidity: function challengeGracePeriodBlocks() view returns(uint64)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) ChallengeGracePeriodBlocks(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "challengeGracePeriodBlocks")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// ChallengeGracePeriodBlocks is a free data retrieval call binding the contract method 0x3be680ea.
//
// Solidity: function challengeGracePeriodBlocks() view returns(uint64)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) ChallengeGracePeriodBlocks() (uint64, error) {
	return _RollupAdminLogicTransitional.Contract.ChallengeGracePeriodBlocks(&_RollupAdminLogicTransitional.CallOpts)
}

// ChallengeGracePeriodBlocks is a free data retrieval call binding the contract method 0x3be680ea.
//
// Solidity: function challengeGracePeriodBlocks() view returns(uint64)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) ChallengeGracePeriodBlocks() (uint64, error) {
	return _RollupAdminLogicTransitional.Contract.ChallengeGracePeriodBlocks(&_RollupAdminLogicTransitional.CallOpts)
}

// ChallengeManager is a free data retrieval call binding the contract method 0x023a96fe.
//
// Solidity: function challengeManager() view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) ChallengeManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "challengeManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ChallengeManager is a free data retrieval call binding the contract method 0x023a96fe.
//
// Solidity: function challengeManager() view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) ChallengeManager() (common.Address, error) {
	return _RollupAdminLogicTransitional.Contract.ChallengeManager(&_RollupAdminLogicTransitional.CallOpts)
}

// ChallengeManager is a free data retrieval call binding the contract method 0x023a96fe.
//
// Solidity: function challengeManager() view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) ChallengeManager() (common.Address, error) {
	return _RollupAdminLogicTransitional.Contract.ChallengeManager(&_RollupAdminLogicTransitional.CallOpts)
}

// ConfirmPeriodBlocks is a free data retrieval call binding the contract method 0x2e7acfa6.
//
// Solidity: function confirmPeriodBlocks() view returns(uint64)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) ConfirmPeriodBlocks(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "confirmPeriodBlocks")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// ConfirmPeriodBlocks is a free data retrieval call binding the contract method 0x2e7acfa6.
//
// Solidity: function confirmPeriodBlocks() view returns(uint64)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) ConfirmPeriodBlocks() (uint64, error) {
	return _RollupAdminLogicTransitional.Contract.ConfirmPeriodBlocks(&_RollupAdminLogicTransitional.CallOpts)
}

// ConfirmPeriodBlocks is a free data retrieval call binding the contract method 0x2e7acfa6.
//
// Solidity: function confirmPeriodBlocks() view returns(uint64)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) ConfirmPeriodBlocks() (uint64, error) {
	return _RollupAdminLogicTransitional.Contract.ConfirmPeriodBlocks(&_RollupAdminLogicTransitional.CallOpts)
}

// GenesisAssertionHash is a free data retrieval call binding the contract method 0x353325e0.
//
// Solidity: function genesisAssertionHash() pure returns(bytes32)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) GenesisAssertionHash(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "genesisAssertionHash")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GenesisAssertionHash is a free data retrieval call binding the contract method 0x353325e0.
//
// Solidity: function genesisAssertionHash() pure returns(bytes32)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) GenesisAssertionHash() ([32]byte, error) {
	return _RollupAdminLogicTransitional.Contract.GenesisAssertionHash(&_RollupAdminLogicTransitional.CallOpts)
}

// GenesisAssertionHash is a free data retrieval call binding the contract method 0x353325e0.
//
// Solidity: function genesisAssertionHash() pure returns(bytes32)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) GenesisAssertionHash() ([32]byte, error) {
	return _RollupAdminLogicTransitional.Contract.GenesisAssertionHash(&_RollupAdminLogicTransitional.CallOpts)
}

// GetAssertion is a free data retrieval call binding the contract method 0x88302884.
//
// Solidity: function getAssertion(bytes32 assertionHash) view returns((uint64,uint64,uint64,bool,uint8,bytes32))
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) GetAssertion(opts *bind.CallOpts, assertionHash [32]byte) (AssertionNode, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "getAssertion", assertionHash)

	if err != nil {
		return *new(AssertionNode), err
	}

	out0 := *abi.ConvertType(out[0], new(AssertionNode)).(*AssertionNode)

	return out0, err

}

// GetAssertion is a free data retrieval call binding the contract method 0x88302884.
//
// Solidity: function getAssertion(bytes32 assertionHash) view returns((uint64,uint64,uint64,bool,uint8,bytes32))
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) GetAssertion(assertionHash [32]byte) (AssertionNode, error) {
	return _RollupAdminLogicTransitional.Contract.GetAssertion(&_RollupAdminLogicTransitional.CallOpts, assertionHash)
}

// GetAssertion is a free data retrieval call binding the contract method 0x88302884.
//
// Solidity: function getAssertion(bytes32 assertionHash) view returns((uint64,uint64,uint64,bool,uint8,bytes32))
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) GetAssertion(assertionHash [32]byte) (AssertionNode, error) {
	return _RollupAdminLogicTransitional.Contract.GetAssertion(&_RollupAdminLogicTransitional.CallOpts, assertionHash)
}

// GetAssertionCreationBlockForLogLookup is a free data retrieval call binding the contract method 0x13c56ca7.
//
// Solidity: function getAssertionCreationBlockForLogLookup(bytes32 assertionHash) view returns(uint256)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) GetAssertionCreationBlockForLogLookup(opts *bind.CallOpts, assertionHash [32]byte) (*big.Int, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "getAssertionCreationBlockForLogLookup", assertionHash)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetAssertionCreationBlockForLogLookup is a free data retrieval call binding the contract method 0x13c56ca7.
//
// Solidity: function getAssertionCreationBlockForLogLookup(bytes32 assertionHash) view returns(uint256)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) GetAssertionCreationBlockForLogLookup(assertionHash [32]byte) (*big.Int, error) {
	return _RollupAdminLogicTransitional.Contract.GetAssertionCreationBlockForLogLookup(&_RollupAdminLogicTransitional.CallOpts, assertionHash)
}

// GetAssertionCreationBlockForLogLookup is a free data retrieval call binding the contract method 0x13c56ca7.
//
// Solidity: function getAssertionCreationBlockForLogLookup(bytes32 assertionHash) view returns(uint256)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) GetAssertionCreationBlockForLogLookup(assertionHash [32]byte) (*big.Int, error) {
	return _RollupAdminLogicTransitional.Contract.GetAssertionCreationBlockForLogLookup(&_RollupAdminLogicTransitional.CallOpts, assertionHash)
}

// GetFirstChildCreationBlock is a free data retrieval call binding the contract method 0x11715585.
//
// Solidity: function getFirstChildCreationBlock(bytes32 assertionHash) view returns(uint64)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) GetFirstChildCreationBlock(opts *bind.CallOpts, assertionHash [32]byte) (uint64, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "getFirstChildCreationBlock", assertionHash)

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// GetFirstChildCreationBlock is a free data retrieval call binding the contract method 0x11715585.
//
// Solidity: function getFirstChildCreationBlock(bytes32 assertionHash) view returns(uint64)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) GetFirstChildCreationBlock(assertionHash [32]byte) (uint64, error) {
	return _RollupAdminLogicTransitional.Contract.GetFirstChildCreationBlock(&_RollupAdminLogicTransitional.CallOpts, assertionHash)
}

// GetFirstChildCreationBlock is a free data retrieval call binding the contract method 0x11715585.
//
// Solidity: function getFirstChildCreationBlock(bytes32 assertionHash) view returns(uint64)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) GetFirstChildCreationBlock(assertionHash [32]byte) (uint64, error) {
	return _RollupAdminLogicTransitional.Contract.GetFirstChildCreationBlock(&_RollupAdminLogicTransitional.CallOpts, assertionHash)
}

// GetSecondChildCreationBlock is a free data retrieval call binding the contract method 0x56bbc9e6.
//
// Solidity: function getSecondChildCreationBlock(bytes32 assertionHash) view returns(uint64)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) GetSecondChildCreationBlock(opts *bind.CallOpts, assertionHash [32]byte) (uint64, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "getSecondChildCreationBlock", assertionHash)

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// GetSecondChildCreationBlock is a free data retrieval call binding the contract method 0x56bbc9e6.
//
// Solidity: function getSecondChildCreationBlock(bytes32 assertionHash) view returns(uint64)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) GetSecondChildCreationBlock(assertionHash [32]byte) (uint64, error) {
	return _RollupAdminLogicTransitional.Contract.GetSecondChildCreationBlock(&_RollupAdminLogicTransitional.CallOpts, assertionHash)
}

// GetSecondChildCreationBlock is a free data retrieval call binding the contract method 0x56bbc9e6.
//
// Solidity: function getSecondChildCreationBlock(bytes32 assertionHash) view returns(uint64)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) GetSecondChildCreationBlock(assertionHash [32]byte) (uint64, error) {
	return _RollupAdminLogicTransitional.Contract.GetSecondChildCreationBlock(&_RollupAdminLogicTransitional.CallOpts, assertionHash)
}

// GetStaker is a free data retrieval call binding the contract method 0xa23c44b1.
//
// Solidity: function getStaker(address staker) view returns((uint256,bytes32,uint64,bool,address))
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) GetStaker(opts *bind.CallOpts, staker common.Address) (IRollupCoreStaker, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "getStaker", staker)

	if err != nil {
		return *new(IRollupCoreStaker), err
	}

	out0 := *abi.ConvertType(out[0], new(IRollupCoreStaker)).(*IRollupCoreStaker)

	return out0, err

}

// GetStaker is a free data retrieval call binding the contract method 0xa23c44b1.
//
// Solidity: function getStaker(address staker) view returns((uint256,bytes32,uint64,bool,address))
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) GetStaker(staker common.Address) (IRollupCoreStaker, error) {
	return _RollupAdminLogicTransitional.Contract.GetStaker(&_RollupAdminLogicTransitional.CallOpts, staker)
}

// GetStaker is a free data retrieval call binding the contract method 0xa23c44b1.
//
// Solidity: function getStaker(address staker) view returns((uint256,bytes32,uint64,bool,address))
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) GetStaker(staker common.Address) (IRollupCoreStaker, error) {
	return _RollupAdminLogicTransitional.Contract.GetStaker(&_RollupAdminLogicTransitional.CallOpts, staker)
}

// GetStakerAddress is a free data retrieval call binding the contract method 0x6ddd3744.
//
// Solidity: function getStakerAddress(uint64 stakerNum) view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) GetStakerAddress(opts *bind.CallOpts, stakerNum uint64) (common.Address, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "getStakerAddress", stakerNum)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetStakerAddress is a free data retrieval call binding the contract method 0x6ddd3744.
//
// Solidity: function getStakerAddress(uint64 stakerNum) view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) GetStakerAddress(stakerNum uint64) (common.Address, error) {
	return _RollupAdminLogicTransitional.Contract.GetStakerAddress(&_RollupAdminLogicTransitional.CallOpts, stakerNum)
}

// GetStakerAddress is a free data retrieval call binding the contract method 0x6ddd3744.
//
// Solidity: function getStakerAddress(uint64 stakerNum) view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) GetStakerAddress(stakerNum uint64) (common.Address, error) {
	return _RollupAdminLogicTransitional.Contract.GetStakerAddress(&_RollupAdminLogicTransitional.CallOpts, stakerNum)
}

// GetValidators is a free data retrieval call binding the contract method 0xb7ab4db5.
//
// Solidity: function getValidators() view returns(address[])
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) GetValidators(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "getValidators")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetValidators is a free data retrieval call binding the contract method 0xb7ab4db5.
//
// Solidity: function getValidators() view returns(address[])
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) GetValidators() ([]common.Address, error) {
	return _RollupAdminLogicTransitional.Contract.GetValidators(&_RollupAdminLogicTransitional.CallOpts)
}

// GetValidators is a free data retrieval call binding the contract method 0xb7ab4db5.
//
// Solidity: function getValidators() view returns(address[])
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) GetValidators() ([]common.Address, error) {
	return _RollupAdminLogicTransitional.Contract.GetValidators(&_RollupAdminLogicTransitional.CallOpts)
}

// Inbox is a free data retrieval call binding the contract method 0xfb0e722b.
//
// Solidity: function inbox() view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) Inbox(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "inbox")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Inbox is a free data retrieval call binding the contract method 0xfb0e722b.
//
// Solidity: function inbox() view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) Inbox() (common.Address, error) {
	return _RollupAdminLogicTransitional.Contract.Inbox(&_RollupAdminLogicTransitional.CallOpts)
}

// Inbox is a free data retrieval call binding the contract method 0xfb0e722b.
//
// Solidity: function inbox() view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) Inbox() (common.Address, error) {
	return _RollupAdminLogicTransitional.Contract.Inbox(&_RollupAdminLogicTransitional.CallOpts)
}

// IsFirstChild is a free data retrieval call binding the contract method 0x30836228.
//
// Solidity: function isFirstChild(bytes32 assertionHash) view returns(bool)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) IsFirstChild(opts *bind.CallOpts, assertionHash [32]byte) (bool, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "isFirstChild", assertionHash)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsFirstChild is a free data retrieval call binding the contract method 0x30836228.
//
// Solidity: function isFirstChild(bytes32 assertionHash) view returns(bool)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) IsFirstChild(assertionHash [32]byte) (bool, error) {
	return _RollupAdminLogicTransitional.Contract.IsFirstChild(&_RollupAdminLogicTransitional.CallOpts, assertionHash)
}

// IsFirstChild is a free data retrieval call binding the contract method 0x30836228.
//
// Solidity: function isFirstChild(bytes32 assertionHash) view returns(bool)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) IsFirstChild(assertionHash [32]byte) (bool, error) {
	return _RollupAdminLogicTransitional.Contract.IsFirstChild(&_RollupAdminLogicTransitional.CallOpts, assertionHash)
}

// IsPending is a free data retrieval call binding the contract method 0xe531d8c7.
//
// Solidity: function isPending(bytes32 assertionHash) view returns(bool)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) IsPending(opts *bind.CallOpts, assertionHash [32]byte) (bool, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "isPending", assertionHash)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsPending is a free data retrieval call binding the contract method 0xe531d8c7.
//
// Solidity: function isPending(bytes32 assertionHash) view returns(bool)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) IsPending(assertionHash [32]byte) (bool, error) {
	return _RollupAdminLogicTransitional.Contract.IsPending(&_RollupAdminLogicTransitional.CallOpts, assertionHash)
}

// IsPending is a free data retrieval call binding the contract method 0xe531d8c7.
//
// Solidity: function isPending(bytes32 assertionHash) view returns(bool)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) IsPending(assertionHash [32]byte) (bool, error) {
	return _RollupAdminLogicTransitional.Contract.IsPending(&_RollupAdminLogicTransitional.CallOpts, assertionHash)
}

// IsStaked is a free data retrieval call binding the contract method 0x6177fd18.
//
// Solidity: function isStaked(address staker) view returns(bool)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) IsStaked(opts *bind.CallOpts, staker common.Address) (bool, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "isStaked", staker)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsStaked is a free data retrieval call binding the contract method 0x6177fd18.
//
// Solidity: function isStaked(address staker) view returns(bool)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) IsStaked(staker common.Address) (bool, error) {
	return _RollupAdminLogicTransitional.Contract.IsStaked(&_RollupAdminLogicTransitional.CallOpts, staker)
}

// IsStaked is a free data retrieval call binding the contract method 0x6177fd18.
//
// Solidity: function isStaked(address staker) view returns(bool)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) IsStaked(staker common.Address) (bool, error) {
	return _RollupAdminLogicTransitional.Contract.IsStaked(&_RollupAdminLogicTransitional.CallOpts, staker)
}

// IsValidator is a free data retrieval call binding the contract method 0xfacd743b.
//
// Solidity: function isValidator(address validator) view returns(bool)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) IsValidator(opts *bind.CallOpts, validator common.Address) (bool, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "isValidator", validator)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsValidator is a free data retrieval call binding the contract method 0xfacd743b.
//
// Solidity: function isValidator(address validator) view returns(bool)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) IsValidator(validator common.Address) (bool, error) {
	return _RollupAdminLogicTransitional.Contract.IsValidator(&_RollupAdminLogicTransitional.CallOpts, validator)
}

// IsValidator is a free data retrieval call binding the contract method 0xfacd743b.
//
// Solidity: function isValidator(address validator) view returns(bool)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) IsValidator(validator common.Address) (bool, error) {
	return _RollupAdminLogicTransitional.Contract.IsValidator(&_RollupAdminLogicTransitional.CallOpts, validator)
}

// LatestConfirmed is a free data retrieval call binding the contract method 0x65f7f80d.
//
// Solidity: function latestConfirmed() view returns(bytes32)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) LatestConfirmed(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "latestConfirmed")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// LatestConfirmed is a free data retrieval call binding the contract method 0x65f7f80d.
//
// Solidity: function latestConfirmed() view returns(bytes32)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) LatestConfirmed() ([32]byte, error) {
	return _RollupAdminLogicTransitional.Contract.LatestConfirmed(&_RollupAdminLogicTransitional.CallOpts)
}

// LatestConfirmed is a free data retrieval call binding the contract method 0x65f7f80d.
//
// Solidity: function latestConfirmed() view returns(bytes32)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) LatestConfirmed() ([32]byte, error) {
	return _RollupAdminLogicTransitional.Contract.LatestConfirmed(&_RollupAdminLogicTransitional.CallOpts)
}

// LatestStakedAssertion is a free data retrieval call binding the contract method 0x2abdd230.
//
// Solidity: function latestStakedAssertion(address staker) view returns(bytes32)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) LatestStakedAssertion(opts *bind.CallOpts, staker common.Address) ([32]byte, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "latestStakedAssertion", staker)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// LatestStakedAssertion is a free data retrieval call binding the contract method 0x2abdd230.
//
// Solidity: function latestStakedAssertion(address staker) view returns(bytes32)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) LatestStakedAssertion(staker common.Address) ([32]byte, error) {
	return _RollupAdminLogicTransitional.Contract.LatestStakedAssertion(&_RollupAdminLogicTransitional.CallOpts, staker)
}

// LatestStakedAssertion is a free data retrieval call binding the contract method 0x2abdd230.
//
// Solidity: function latestStakedAssertion(address staker) view returns(bytes32)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) LatestStakedAssertion(staker common.Address) ([32]byte, error) {
	return _RollupAdminLogicTransitional.Contract.LatestStakedAssertion(&_RollupAdminLogicTransitional.CallOpts, staker)
}

// LoserStakeEscrow is a free data retrieval call binding the contract method 0xf065de3f.
//
// Solidity: function loserStakeEscrow() view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) LoserStakeEscrow(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "loserStakeEscrow")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// LoserStakeEscrow is a free data retrieval call binding the contract method 0xf065de3f.
//
// Solidity: function loserStakeEscrow() view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) LoserStakeEscrow() (common.Address, error) {
	return _RollupAdminLogicTransitional.Contract.LoserStakeEscrow(&_RollupAdminLogicTransitional.CallOpts)
}

// LoserStakeEscrow is a free data retrieval call binding the contract method 0xf065de3f.
//
// Solidity: function loserStakeEscrow() view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) LoserStakeEscrow() (common.Address, error) {
	return _RollupAdminLogicTransitional.Contract.LoserStakeEscrow(&_RollupAdminLogicTransitional.CallOpts)
}

// MelConfig is a free data retrieval call binding the contract method 0xfe1902f5.
//
// Solidity: function melConfig() view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) MelConfig(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "melConfig")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// MelConfig is a free data retrieval call binding the contract method 0xfe1902f5.
//
// Solidity: function melConfig() view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) MelConfig() (common.Address, error) {
	return _RollupAdminLogicTransitional.Contract.MelConfig(&_RollupAdminLogicTransitional.CallOpts)
}

// MelConfig is a free data retrieval call binding the contract method 0xfe1902f5.
//
// Solidity: function melConfig() view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) MelConfig() (common.Address, error) {
	return _RollupAdminLogicTransitional.Contract.MelConfig(&_RollupAdminLogicTransitional.CallOpts)
}

// MinimumAssertionPeriod is a free data retrieval call binding the contract method 0x45e38b64.
//
// Solidity: function minimumAssertionPeriod() view returns(uint256)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) MinimumAssertionPeriod(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "minimumAssertionPeriod")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MinimumAssertionPeriod is a free data retrieval call binding the contract method 0x45e38b64.
//
// Solidity: function minimumAssertionPeriod() view returns(uint256)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) MinimumAssertionPeriod() (*big.Int, error) {
	return _RollupAdminLogicTransitional.Contract.MinimumAssertionPeriod(&_RollupAdminLogicTransitional.CallOpts)
}

// MinimumAssertionPeriod is a free data retrieval call binding the contract method 0x45e38b64.
//
// Solidity: function minimumAssertionPeriod() view returns(uint256)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) MinimumAssertionPeriod() (*big.Int, error) {
	return _RollupAdminLogicTransitional.Contract.MinimumAssertionPeriod(&_RollupAdminLogicTransitional.CallOpts)
}

// Outbox is a free data retrieval call binding the contract method 0xce11e6ab.
//
// Solidity: function outbox() view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) Outbox(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "outbox")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Outbox is a free data retrieval call binding the contract method 0xce11e6ab.
//
// Solidity: function outbox() view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) Outbox() (common.Address, error) {
	return _RollupAdminLogicTransitional.Contract.Outbox(&_RollupAdminLogicTransitional.CallOpts)
}

// Outbox is a free data retrieval call binding the contract method 0xce11e6ab.
//
// Solidity: function outbox() view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) Outbox() (common.Address, error) {
	return _RollupAdminLogicTransitional.Contract.Outbox(&_RollupAdminLogicTransitional.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) Paused() (bool, error) {
	return _RollupAdminLogicTransitional.Contract.Paused(&_RollupAdminLogicTransitional.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) Paused() (bool, error) {
	return _RollupAdminLogicTransitional.Contract.Paused(&_RollupAdminLogicTransitional.CallOpts)
}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) ProxiableUUID(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "proxiableUUID")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) ProxiableUUID() ([32]byte, error) {
	return _RollupAdminLogicTransitional.Contract.ProxiableUUID(&_RollupAdminLogicTransitional.CallOpts)
}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) ProxiableUUID() ([32]byte, error) {
	return _RollupAdminLogicTransitional.Contract.ProxiableUUID(&_RollupAdminLogicTransitional.CallOpts)
}

// RollupDeploymentBlock is a free data retrieval call binding the contract method 0x1b1689e9.
//
// Solidity: function rollupDeploymentBlock() view returns(uint256)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) RollupDeploymentBlock(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "rollupDeploymentBlock")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RollupDeploymentBlock is a free data retrieval call binding the contract method 0x1b1689e9.
//
// Solidity: function rollupDeploymentBlock() view returns(uint256)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) RollupDeploymentBlock() (*big.Int, error) {
	return _RollupAdminLogicTransitional.Contract.RollupDeploymentBlock(&_RollupAdminLogicTransitional.CallOpts)
}

// RollupDeploymentBlock is a free data retrieval call binding the contract method 0x1b1689e9.
//
// Solidity: function rollupDeploymentBlock() view returns(uint256)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) RollupDeploymentBlock() (*big.Int, error) {
	return _RollupAdminLogicTransitional.Contract.RollupDeploymentBlock(&_RollupAdminLogicTransitional.CallOpts)
}

// RollupEventInbox is a free data retrieval call binding the contract method 0xaa38a6e7.
//
// Solidity: function rollupEventInbox() view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) RollupEventInbox(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "rollupEventInbox")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// RollupEventInbox is a free data retrieval call binding the contract method 0xaa38a6e7.
//
// Solidity: function rollupEventInbox() view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) RollupEventInbox() (common.Address, error) {
	return _RollupAdminLogicTransitional.Contract.RollupEventInbox(&_RollupAdminLogicTransitional.CallOpts)
}

// RollupEventInbox is a free data retrieval call binding the contract method 0xaa38a6e7.
//
// Solidity: function rollupEventInbox() view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) RollupEventInbox() (common.Address, error) {
	return _RollupAdminLogicTransitional.Contract.RollupEventInbox(&_RollupAdminLogicTransitional.CallOpts)
}

// SequencerInbox is a free data retrieval call binding the contract method 0xee35f327.
//
// Solidity: function sequencerInbox() view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) SequencerInbox(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "sequencerInbox")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// SequencerInbox is a free data retrieval call binding the contract method 0xee35f327.
//
// Solidity: function sequencerInbox() view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) SequencerInbox() (common.Address, error) {
	return _RollupAdminLogicTransitional.Contract.SequencerInbox(&_RollupAdminLogicTransitional.CallOpts)
}

// SequencerInbox is a free data retrieval call binding the contract method 0xee35f327.
//
// Solidity: function sequencerInbox() view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) SequencerInbox() (common.Address, error) {
	return _RollupAdminLogicTransitional.Contract.SequencerInbox(&_RollupAdminLogicTransitional.CallOpts)
}

// StakeToken is a free data retrieval call binding the contract method 0x51ed6a30.
//
// Solidity: function stakeToken() view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) StakeToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "stakeToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// StakeToken is a free data retrieval call binding the contract method 0x51ed6a30.
//
// Solidity: function stakeToken() view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) StakeToken() (common.Address, error) {
	return _RollupAdminLogicTransitional.Contract.StakeToken(&_RollupAdminLogicTransitional.CallOpts)
}

// StakeToken is a free data retrieval call binding the contract method 0x51ed6a30.
//
// Solidity: function stakeToken() view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) StakeToken() (common.Address, error) {
	return _RollupAdminLogicTransitional.Contract.StakeToken(&_RollupAdminLogicTransitional.CallOpts)
}

// StakerCount is a free data retrieval call binding the contract method 0xdff69787.
//
// Solidity: function stakerCount() view returns(uint64)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) StakerCount(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "stakerCount")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// StakerCount is a free data retrieval call binding the contract method 0xdff69787.
//
// Solidity: function stakerCount() view returns(uint64)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) StakerCount() (uint64, error) {
	return _RollupAdminLogicTransitional.Contract.StakerCount(&_RollupAdminLogicTransitional.CallOpts)
}

// StakerCount is a free data retrieval call binding the contract method 0xdff69787.
//
// Solidity: function stakerCount() view returns(uint64)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) StakerCount() (uint64, error) {
	return _RollupAdminLogicTransitional.Contract.StakerCount(&_RollupAdminLogicTransitional.CallOpts)
}

// TotalWithdrawableFunds is a free data retrieval call binding the contract method 0x71ef232c.
//
// Solidity: function totalWithdrawableFunds() view returns(uint256)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) TotalWithdrawableFunds(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "totalWithdrawableFunds")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalWithdrawableFunds is a free data retrieval call binding the contract method 0x71ef232c.
//
// Solidity: function totalWithdrawableFunds() view returns(uint256)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) TotalWithdrawableFunds() (*big.Int, error) {
	return _RollupAdminLogicTransitional.Contract.TotalWithdrawableFunds(&_RollupAdminLogicTransitional.CallOpts)
}

// TotalWithdrawableFunds is a free data retrieval call binding the contract method 0x71ef232c.
//
// Solidity: function totalWithdrawableFunds() view returns(uint256)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) TotalWithdrawableFunds() (*big.Int, error) {
	return _RollupAdminLogicTransitional.Contract.TotalWithdrawableFunds(&_RollupAdminLogicTransitional.CallOpts)
}

// ValidateAssertionHash is a free data retrieval call binding the contract method 0xe51019a6.
//
// Solidity: function validateAssertionHash(bytes32 assertionHash, ((bytes32[2],uint64[2]),uint8,bytes32) state, bytes32 prevAssertionHash, bytes32 inboxAcc) pure returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) ValidateAssertionHash(opts *bind.CallOpts, assertionHash [32]byte, state AssertionState, prevAssertionHash [32]byte, inboxAcc [32]byte) error {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "validateAssertionHash", assertionHash, state, prevAssertionHash, inboxAcc)

	if err != nil {
		return err
	}

	return err

}

// ValidateAssertionHash is a free data retrieval call binding the contract method 0xe51019a6.
//
// Solidity: function validateAssertionHash(bytes32 assertionHash, ((bytes32[2],uint64[2]),uint8,bytes32) state, bytes32 prevAssertionHash, bytes32 inboxAcc) pure returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) ValidateAssertionHash(assertionHash [32]byte, state AssertionState, prevAssertionHash [32]byte, inboxAcc [32]byte) error {
	return _RollupAdminLogicTransitional.Contract.ValidateAssertionHash(&_RollupAdminLogicTransitional.CallOpts, assertionHash, state, prevAssertionHash, inboxAcc)
}

// ValidateAssertionHash is a free data retrieval call binding the contract method 0xe51019a6.
//
// Solidity: function validateAssertionHash(bytes32 assertionHash, ((bytes32[2],uint64[2]),uint8,bytes32) state, bytes32 prevAssertionHash, bytes32 inboxAcc) pure returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) ValidateAssertionHash(assertionHash [32]byte, state AssertionState, prevAssertionHash [32]byte, inboxAcc [32]byte) error {
	return _RollupAdminLogicTransitional.Contract.ValidateAssertionHash(&_RollupAdminLogicTransitional.CallOpts, assertionHash, state, prevAssertionHash, inboxAcc)
}

// ValidateConfig04972af9 is a free data retrieval call binding the contract method 0x04972af9.
//
// Solidity: function validateConfig(bytes32 assertionHash, (bytes32,uint256,address,uint64,uint64) configData) view returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) ValidateConfig04972af9(opts *bind.CallOpts, assertionHash [32]byte, configData LegacyConfigData) error {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "validateConfig", assertionHash, configData)

	if err != nil {
		return err
	}

	return err

}

// ValidateConfig04972af9 is a free data retrieval call binding the contract method 0x04972af9.
//
// Solidity: function validateConfig(bytes32 assertionHash, (bytes32,uint256,address,uint64,uint64) configData) view returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) ValidateConfig04972af9(assertionHash [32]byte, configData LegacyConfigData) error {
	return _RollupAdminLogicTransitional.Contract.ValidateConfig04972af9(&_RollupAdminLogicTransitional.CallOpts, assertionHash, configData)
}

// ValidateConfig04972af9 is a free data retrieval call binding the contract method 0x04972af9.
//
// Solidity: function validateConfig(bytes32 assertionHash, (bytes32,uint256,address,uint64,uint64) configData) view returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) ValidateConfig04972af9(assertionHash [32]byte, configData LegacyConfigData) error {
	return _RollupAdminLogicTransitional.Contract.ValidateConfig04972af9(&_RollupAdminLogicTransitional.CallOpts, assertionHash, configData)
}

// ValidateConfigd13666eb is a free data retrieval call binding the contract method 0xd13666eb.
//
// Solidity: function validateConfig(bytes32 assertionHash, (bytes32,uint256,address,uint64,bytes32) configData) view returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) ValidateConfigd13666eb(opts *bind.CallOpts, assertionHash [32]byte, configData ConfigData) error {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "validateConfig0", assertionHash, configData)

	if err != nil {
		return err
	}

	return err

}

// ValidateConfigd13666eb is a free data retrieval call binding the contract method 0xd13666eb.
//
// Solidity: function validateConfig(bytes32 assertionHash, (bytes32,uint256,address,uint64,bytes32) configData) view returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) ValidateConfigd13666eb(assertionHash [32]byte, configData ConfigData) error {
	return _RollupAdminLogicTransitional.Contract.ValidateConfigd13666eb(&_RollupAdminLogicTransitional.CallOpts, assertionHash, configData)
}

// ValidateConfigd13666eb is a free data retrieval call binding the contract method 0xd13666eb.
//
// Solidity: function validateConfig(bytes32 assertionHash, (bytes32,uint256,address,uint64,bytes32) configData) view returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) ValidateConfigd13666eb(assertionHash [32]byte, configData ConfigData) error {
	return _RollupAdminLogicTransitional.Contract.ValidateConfigd13666eb(&_RollupAdminLogicTransitional.CallOpts, assertionHash, configData)
}

// ValidatorAfkBlocks is a free data retrieval call binding the contract method 0xe6b3082c.
//
// Solidity: function validatorAfkBlocks() view returns(uint64)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) ValidatorAfkBlocks(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "validatorAfkBlocks")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// ValidatorAfkBlocks is a free data retrieval call binding the contract method 0xe6b3082c.
//
// Solidity: function validatorAfkBlocks() view returns(uint64)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) ValidatorAfkBlocks() (uint64, error) {
	return _RollupAdminLogicTransitional.Contract.ValidatorAfkBlocks(&_RollupAdminLogicTransitional.CallOpts)
}

// ValidatorAfkBlocks is a free data retrieval call binding the contract method 0xe6b3082c.
//
// Solidity: function validatorAfkBlocks() view returns(uint64)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) ValidatorAfkBlocks() (uint64, error) {
	return _RollupAdminLogicTransitional.Contract.ValidatorAfkBlocks(&_RollupAdminLogicTransitional.CallOpts)
}

// ValidatorWalletCreator is a free data retrieval call binding the contract method 0xbc45e0ae.
//
// Solidity: function validatorWalletCreator() view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) ValidatorWalletCreator(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "validatorWalletCreator")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ValidatorWalletCreator is a free data retrieval call binding the contract method 0xbc45e0ae.
//
// Solidity: function validatorWalletCreator() view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) ValidatorWalletCreator() (common.Address, error) {
	return _RollupAdminLogicTransitional.Contract.ValidatorWalletCreator(&_RollupAdminLogicTransitional.CallOpts)
}

// ValidatorWalletCreator is a free data retrieval call binding the contract method 0xbc45e0ae.
//
// Solidity: function validatorWalletCreator() view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) ValidatorWalletCreator() (common.Address, error) {
	return _RollupAdminLogicTransitional.Contract.ValidatorWalletCreator(&_RollupAdminLogicTransitional.CallOpts)
}

// ValidatorWhitelistDisabled is a free data retrieval call binding the contract method 0x12ab3d3b.
//
// Solidity: function validatorWhitelistDisabled() view returns(bool)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) ValidatorWhitelistDisabled(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "validatorWhitelistDisabled")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// ValidatorWhitelistDisabled is a free data retrieval call binding the contract method 0x12ab3d3b.
//
// Solidity: function validatorWhitelistDisabled() view returns(bool)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) ValidatorWhitelistDisabled() (bool, error) {
	return _RollupAdminLogicTransitional.Contract.ValidatorWhitelistDisabled(&_RollupAdminLogicTransitional.CallOpts)
}

// ValidatorWhitelistDisabled is a free data retrieval call binding the contract method 0x12ab3d3b.
//
// Solidity: function validatorWhitelistDisabled() view returns(bool)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) ValidatorWhitelistDisabled() (bool, error) {
	return _RollupAdminLogicTransitional.Contract.ValidatorWhitelistDisabled(&_RollupAdminLogicTransitional.CallOpts)
}

// WasmModuleRoot is a free data retrieval call binding the contract method 0x8ee1a126.
//
// Solidity: function wasmModuleRoot() view returns(bytes32)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) WasmModuleRoot(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "wasmModuleRoot")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// WasmModuleRoot is a free data retrieval call binding the contract method 0x8ee1a126.
//
// Solidity: function wasmModuleRoot() view returns(bytes32)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) WasmModuleRoot() ([32]byte, error) {
	return _RollupAdminLogicTransitional.Contract.WasmModuleRoot(&_RollupAdminLogicTransitional.CallOpts)
}

// WasmModuleRoot is a free data retrieval call binding the contract method 0x8ee1a126.
//
// Solidity: function wasmModuleRoot() view returns(bytes32)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) WasmModuleRoot() ([32]byte, error) {
	return _RollupAdminLogicTransitional.Contract.WasmModuleRoot(&_RollupAdminLogicTransitional.CallOpts)
}

// WithdrawableFunds is a free data retrieval call binding the contract method 0x2f30cabd.
//
// Solidity: function withdrawableFunds(address user) view returns(uint256)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) WithdrawableFunds(opts *bind.CallOpts, user common.Address) (*big.Int, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "withdrawableFunds", user)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// WithdrawableFunds is a free data retrieval call binding the contract method 0x2f30cabd.
//
// Solidity: function withdrawableFunds(address user) view returns(uint256)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) WithdrawableFunds(user common.Address) (*big.Int, error) {
	return _RollupAdminLogicTransitional.Contract.WithdrawableFunds(&_RollupAdminLogicTransitional.CallOpts, user)
}

// WithdrawableFunds is a free data retrieval call binding the contract method 0x2f30cabd.
//
// Solidity: function withdrawableFunds(address user) view returns(uint256)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) WithdrawableFunds(user common.Address) (*big.Int, error) {
	return _RollupAdminLogicTransitional.Contract.WithdrawableFunds(&_RollupAdminLogicTransitional.CallOpts, user)
}

// WithdrawalAddress is a free data retrieval call binding the contract method 0x84728cd0.
//
// Solidity: function withdrawalAddress(address staker) view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCaller) WithdrawalAddress(opts *bind.CallOpts, staker common.Address) (common.Address, error) {
	var out []interface{}
	err := _RollupAdminLogicTransitional.contract.Call(opts, &out, "withdrawalAddress", staker)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// WithdrawalAddress is a free data retrieval call binding the contract method 0x84728cd0.
//
// Solidity: function withdrawalAddress(address staker) view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) WithdrawalAddress(staker common.Address) (common.Address, error) {
	return _RollupAdminLogicTransitional.Contract.WithdrawalAddress(&_RollupAdminLogicTransitional.CallOpts, staker)
}

// WithdrawalAddress is a free data retrieval call binding the contract method 0x84728cd0.
//
// Solidity: function withdrawalAddress(address staker) view returns(address)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalCallerSession) WithdrawalAddress(staker common.Address) (common.Address, error) {
	return _RollupAdminLogicTransitional.Contract.WithdrawalAddress(&_RollupAdminLogicTransitional.CallOpts, staker)
}

// DecreaseBaseStake is a paid mutator transaction binding the contract method 0x3d64074a.
//
// Solidity: function decreaseBaseStake(uint256 newBaseStake, bytes32 latestTargetParentChainBlockHash) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactor) DecreaseBaseStake(opts *bind.TransactOpts, newBaseStake *big.Int, latestTargetParentChainBlockHash [32]byte) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.contract.Transact(opts, "decreaseBaseStake", newBaseStake, latestTargetParentChainBlockHash)
}

// DecreaseBaseStake is a paid mutator transaction binding the contract method 0x3d64074a.
//
// Solidity: function decreaseBaseStake(uint256 newBaseStake, bytes32 latestTargetParentChainBlockHash) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) DecreaseBaseStake(newBaseStake *big.Int, latestTargetParentChainBlockHash [32]byte) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.DecreaseBaseStake(&_RollupAdminLogicTransitional.TransactOpts, newBaseStake, latestTargetParentChainBlockHash)
}

// DecreaseBaseStake is a paid mutator transaction binding the contract method 0x3d64074a.
//
// Solidity: function decreaseBaseStake(uint256 newBaseStake, bytes32 latestTargetParentChainBlockHash) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactorSession) DecreaseBaseStake(newBaseStake *big.Int, latestTargetParentChainBlockHash [32]byte) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.DecreaseBaseStake(&_RollupAdminLogicTransitional.TransactOpts, newBaseStake, latestTargetParentChainBlockHash)
}

// ForceConfirmAssertion is a paid mutator transaction binding the contract method 0x5bf03833.
//
// Solidity: function forceConfirmAssertion(bytes32 assertionHash, bytes32 parentAssertionHash, ((bytes32[2],uint64[2]),uint8,bytes32) confirmState, bytes32 inboxAcc) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactor) ForceConfirmAssertion(opts *bind.TransactOpts, assertionHash [32]byte, parentAssertionHash [32]byte, confirmState AssertionState, inboxAcc [32]byte) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.contract.Transact(opts, "forceConfirmAssertion", assertionHash, parentAssertionHash, confirmState, inboxAcc)
}

// ForceConfirmAssertion is a paid mutator transaction binding the contract method 0x5bf03833.
//
// Solidity: function forceConfirmAssertion(bytes32 assertionHash, bytes32 parentAssertionHash, ((bytes32[2],uint64[2]),uint8,bytes32) confirmState, bytes32 inboxAcc) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) ForceConfirmAssertion(assertionHash [32]byte, parentAssertionHash [32]byte, confirmState AssertionState, inboxAcc [32]byte) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.ForceConfirmAssertion(&_RollupAdminLogicTransitional.TransactOpts, assertionHash, parentAssertionHash, confirmState, inboxAcc)
}

// ForceConfirmAssertion is a paid mutator transaction binding the contract method 0x5bf03833.
//
// Solidity: function forceConfirmAssertion(bytes32 assertionHash, bytes32 parentAssertionHash, ((bytes32[2],uint64[2]),uint8,bytes32) confirmState, bytes32 inboxAcc) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactorSession) ForceConfirmAssertion(assertionHash [32]byte, parentAssertionHash [32]byte, confirmState AssertionState, inboxAcc [32]byte) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.ForceConfirmAssertion(&_RollupAdminLogicTransitional.TransactOpts, assertionHash, parentAssertionHash, confirmState, inboxAcc)
}

// ForceCreateAssertion32b7eefb is a paid mutator transaction binding the contract method 0x32b7eefb.
//
// Solidity: function forceCreateAssertion(bytes32 prevAssertionHash, ((bytes32,bytes32,(bytes32,uint256,address,uint64,bytes32)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactor) ForceCreateAssertion32b7eefb(opts *bind.TransactOpts, prevAssertionHash [32]byte, assertion AssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.contract.Transact(opts, "forceCreateAssertion", prevAssertionHash, assertion, expectedAssertionHash)
}

// ForceCreateAssertion32b7eefb is a paid mutator transaction binding the contract method 0x32b7eefb.
//
// Solidity: function forceCreateAssertion(bytes32 prevAssertionHash, ((bytes32,bytes32,(bytes32,uint256,address,uint64,bytes32)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) ForceCreateAssertion32b7eefb(prevAssertionHash [32]byte, assertion AssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.ForceCreateAssertion32b7eefb(&_RollupAdminLogicTransitional.TransactOpts, prevAssertionHash, assertion, expectedAssertionHash)
}

// ForceCreateAssertion32b7eefb is a paid mutator transaction binding the contract method 0x32b7eefb.
//
// Solidity: function forceCreateAssertion(bytes32 prevAssertionHash, ((bytes32,bytes32,(bytes32,uint256,address,uint64,bytes32)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactorSession) ForceCreateAssertion32b7eefb(prevAssertionHash [32]byte, assertion AssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.ForceCreateAssertion32b7eefb(&_RollupAdminLogicTransitional.TransactOpts, prevAssertionHash, assertion, expectedAssertionHash)
}

// ForceCreateAssertion9a7b4556 is a paid mutator transaction binding the contract method 0x9a7b4556.
//
// Solidity: function forceCreateAssertion(bytes32 prevAssertionHash, ((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactor) ForceCreateAssertion9a7b4556(opts *bind.TransactOpts, prevAssertionHash [32]byte, assertion LegacyAssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.contract.Transact(opts, "forceCreateAssertion0", prevAssertionHash, assertion, expectedAssertionHash)
}

// ForceCreateAssertion9a7b4556 is a paid mutator transaction binding the contract method 0x9a7b4556.
//
// Solidity: function forceCreateAssertion(bytes32 prevAssertionHash, ((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) ForceCreateAssertion9a7b4556(prevAssertionHash [32]byte, assertion LegacyAssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.ForceCreateAssertion9a7b4556(&_RollupAdminLogicTransitional.TransactOpts, prevAssertionHash, assertion, expectedAssertionHash)
}

// ForceCreateAssertion9a7b4556 is a paid mutator transaction binding the contract method 0x9a7b4556.
//
// Solidity: function forceCreateAssertion(bytes32 prevAssertionHash, ((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactorSession) ForceCreateAssertion9a7b4556(prevAssertionHash [32]byte, assertion LegacyAssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.ForceCreateAssertion9a7b4556(&_RollupAdminLogicTransitional.TransactOpts, prevAssertionHash, assertion, expectedAssertionHash)
}

// ForceRefundStaker is a paid mutator transaction binding the contract method 0x7c75c298.
//
// Solidity: function forceRefundStaker(address[] staker) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactor) ForceRefundStaker(opts *bind.TransactOpts, staker []common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.contract.Transact(opts, "forceRefundStaker", staker)
}

// ForceRefundStaker is a paid mutator transaction binding the contract method 0x7c75c298.
//
// Solidity: function forceRefundStaker(address[] staker) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) ForceRefundStaker(staker []common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.ForceRefundStaker(&_RollupAdminLogicTransitional.TransactOpts, staker)
}

// ForceRefundStaker is a paid mutator transaction binding the contract method 0x7c75c298.
//
// Solidity: function forceRefundStaker(address[] staker) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactorSession) ForceRefundStaker(staker []common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.ForceRefundStaker(&_RollupAdminLogicTransitional.TransactOpts, staker)
}

// IncreaseBaseStake is a paid mutator transaction binding the contract method 0x8c69f782.
//
// Solidity: function increaseBaseStake(uint256 newBaseStake) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactor) IncreaseBaseStake(opts *bind.TransactOpts, newBaseStake *big.Int) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.contract.Transact(opts, "increaseBaseStake", newBaseStake)
}

// IncreaseBaseStake is a paid mutator transaction binding the contract method 0x8c69f782.
//
// Solidity: function increaseBaseStake(uint256 newBaseStake) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) IncreaseBaseStake(newBaseStake *big.Int) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.IncreaseBaseStake(&_RollupAdminLogicTransitional.TransactOpts, newBaseStake)
}

// IncreaseBaseStake is a paid mutator transaction binding the contract method 0x8c69f782.
//
// Solidity: function increaseBaseStake(uint256 newBaseStake) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactorSession) IncreaseBaseStake(newBaseStake *big.Int) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.IncreaseBaseStake(&_RollupAdminLogicTransitional.TransactOpts, newBaseStake)
}

// Initialize is a paid mutator transaction binding the contract method 0x3c37055b.
//
// Solidity: function initialize((uint64,address,uint256,bytes32,address,address,uint256,string,uint256,uint64,uint256[],(uint256,uint256,uint256,uint256),uint256,uint256,uint256,((bytes32[2],uint64[2]),uint8,bytes32),address,uint8,uint64,(uint64,uint64,uint64),uint256) config, (address,address,address,address,address,address,address,address,address,address) connectedContracts) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactor) Initialize(opts *bind.TransactOpts, config Config, connectedContracts ContractDependencies) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.contract.Transact(opts, "initialize", config, connectedContracts)
}

// Initialize is a paid mutator transaction binding the contract method 0x3c37055b.
//
// Solidity: function initialize((uint64,address,uint256,bytes32,address,address,uint256,string,uint256,uint64,uint256[],(uint256,uint256,uint256,uint256),uint256,uint256,uint256,((bytes32[2],uint64[2]),uint8,bytes32),address,uint8,uint64,(uint64,uint64,uint64),uint256) config, (address,address,address,address,address,address,address,address,address,address) connectedContracts) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) Initialize(config Config, connectedContracts ContractDependencies) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.Initialize(&_RollupAdminLogicTransitional.TransactOpts, config, connectedContracts)
}

// Initialize is a paid mutator transaction binding the contract method 0x3c37055b.
//
// Solidity: function initialize((uint64,address,uint256,bytes32,address,address,uint256,string,uint256,uint64,uint256[],(uint256,uint256,uint256,uint256),uint256,uint256,uint256,((bytes32[2],uint64[2]),uint8,bytes32),address,uint8,uint64,(uint64,uint64,uint64),uint256) config, (address,address,address,address,address,address,address,address,address,address) connectedContracts) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactorSession) Initialize(config Config, connectedContracts ContractDependencies) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.Initialize(&_RollupAdminLogicTransitional.TransactOpts, config, connectedContracts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactor) Pause(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.contract.Transact(opts, "pause")
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) Pause() (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.Pause(&_RollupAdminLogicTransitional.TransactOpts)
}

// Pause is a paid mutator transaction binding the contract method 0x8456cb59.
//
// Solidity: function pause() returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactorSession) Pause() (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.Pause(&_RollupAdminLogicTransitional.TransactOpts)
}

// PostUpgradeInit is a paid mutator transaction binding the contract method 0xc474d2c5.
//
// Solidity: function postUpgradeInit(address _melConfig) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactor) PostUpgradeInit(opts *bind.TransactOpts, _melConfig common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.contract.Transact(opts, "postUpgradeInit", _melConfig)
}

// PostUpgradeInit is a paid mutator transaction binding the contract method 0xc474d2c5.
//
// Solidity: function postUpgradeInit(address _melConfig) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) PostUpgradeInit(_melConfig common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.PostUpgradeInit(&_RollupAdminLogicTransitional.TransactOpts, _melConfig)
}

// PostUpgradeInit is a paid mutator transaction binding the contract method 0xc474d2c5.
//
// Solidity: function postUpgradeInit(address _melConfig) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactorSession) PostUpgradeInit(_melConfig common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.PostUpgradeInit(&_RollupAdminLogicTransitional.TransactOpts, _melConfig)
}

// RemoveOldOutbox is a paid mutator transaction binding the contract method 0x567ca41b.
//
// Solidity: function removeOldOutbox(address _outbox) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactor) RemoveOldOutbox(opts *bind.TransactOpts, _outbox common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.contract.Transact(opts, "removeOldOutbox", _outbox)
}

// RemoveOldOutbox is a paid mutator transaction binding the contract method 0x567ca41b.
//
// Solidity: function removeOldOutbox(address _outbox) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) RemoveOldOutbox(_outbox common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.RemoveOldOutbox(&_RollupAdminLogicTransitional.TransactOpts, _outbox)
}

// RemoveOldOutbox is a paid mutator transaction binding the contract method 0x567ca41b.
//
// Solidity: function removeOldOutbox(address _outbox) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactorSession) RemoveOldOutbox(_outbox common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.RemoveOldOutbox(&_RollupAdminLogicTransitional.TransactOpts, _outbox)
}

// Resume is a paid mutator transaction binding the contract method 0x046f7da2.
//
// Solidity: function resume() returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactor) Resume(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.contract.Transact(opts, "resume")
}

// Resume is a paid mutator transaction binding the contract method 0x046f7da2.
//
// Solidity: function resume() returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) Resume() (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.Resume(&_RollupAdminLogicTransitional.TransactOpts)
}

// Resume is a paid mutator transaction binding the contract method 0x046f7da2.
//
// Solidity: function resume() returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactorSession) Resume() (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.Resume(&_RollupAdminLogicTransitional.TransactOpts)
}

// SetAnyTrustFastConfirmer is a paid mutator transaction binding the contract method 0x0d561b37.
//
// Solidity: function setAnyTrustFastConfirmer(address _anyTrustFastConfirmer) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactor) SetAnyTrustFastConfirmer(opts *bind.TransactOpts, _anyTrustFastConfirmer common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.contract.Transact(opts, "setAnyTrustFastConfirmer", _anyTrustFastConfirmer)
}

// SetAnyTrustFastConfirmer is a paid mutator transaction binding the contract method 0x0d561b37.
//
// Solidity: function setAnyTrustFastConfirmer(address _anyTrustFastConfirmer) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) SetAnyTrustFastConfirmer(_anyTrustFastConfirmer common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.SetAnyTrustFastConfirmer(&_RollupAdminLogicTransitional.TransactOpts, _anyTrustFastConfirmer)
}

// SetAnyTrustFastConfirmer is a paid mutator transaction binding the contract method 0x0d561b37.
//
// Solidity: function setAnyTrustFastConfirmer(address _anyTrustFastConfirmer) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactorSession) SetAnyTrustFastConfirmer(_anyTrustFastConfirmer common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.SetAnyTrustFastConfirmer(&_RollupAdminLogicTransitional.TransactOpts, _anyTrustFastConfirmer)
}

// SetChallengeManager is a paid mutator transaction binding the contract method 0xb7626e73.
//
// Solidity: function setChallengeManager(address _challengeManager) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactor) SetChallengeManager(opts *bind.TransactOpts, _challengeManager common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.contract.Transact(opts, "setChallengeManager", _challengeManager)
}

// SetChallengeManager is a paid mutator transaction binding the contract method 0xb7626e73.
//
// Solidity: function setChallengeManager(address _challengeManager) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) SetChallengeManager(_challengeManager common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.SetChallengeManager(&_RollupAdminLogicTransitional.TransactOpts, _challengeManager)
}

// SetChallengeManager is a paid mutator transaction binding the contract method 0xb7626e73.
//
// Solidity: function setChallengeManager(address _challengeManager) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactorSession) SetChallengeManager(_challengeManager common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.SetChallengeManager(&_RollupAdminLogicTransitional.TransactOpts, _challengeManager)
}

// SetConfirmPeriodBlocks is a paid mutator transaction binding the contract method 0xce66d05c.
//
// Solidity: function setConfirmPeriodBlocks(uint64 newConfirmPeriod) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactor) SetConfirmPeriodBlocks(opts *bind.TransactOpts, newConfirmPeriod uint64) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.contract.Transact(opts, "setConfirmPeriodBlocks", newConfirmPeriod)
}

// SetConfirmPeriodBlocks is a paid mutator transaction binding the contract method 0xce66d05c.
//
// Solidity: function setConfirmPeriodBlocks(uint64 newConfirmPeriod) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) SetConfirmPeriodBlocks(newConfirmPeriod uint64) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.SetConfirmPeriodBlocks(&_RollupAdminLogicTransitional.TransactOpts, newConfirmPeriod)
}

// SetConfirmPeriodBlocks is a paid mutator transaction binding the contract method 0xce66d05c.
//
// Solidity: function setConfirmPeriodBlocks(uint64 newConfirmPeriod) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactorSession) SetConfirmPeriodBlocks(newConfirmPeriod uint64) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.SetConfirmPeriodBlocks(&_RollupAdminLogicTransitional.TransactOpts, newConfirmPeriod)
}

// SetDelayedInbox is a paid mutator transaction binding the contract method 0x47fb24c5.
//
// Solidity: function setDelayedInbox(address _inbox, bool _enabled) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactor) SetDelayedInbox(opts *bind.TransactOpts, _inbox common.Address, _enabled bool) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.contract.Transact(opts, "setDelayedInbox", _inbox, _enabled)
}

// SetDelayedInbox is a paid mutator transaction binding the contract method 0x47fb24c5.
//
// Solidity: function setDelayedInbox(address _inbox, bool _enabled) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) SetDelayedInbox(_inbox common.Address, _enabled bool) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.SetDelayedInbox(&_RollupAdminLogicTransitional.TransactOpts, _inbox, _enabled)
}

// SetDelayedInbox is a paid mutator transaction binding the contract method 0x47fb24c5.
//
// Solidity: function setDelayedInbox(address _inbox, bool _enabled) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactorSession) SetDelayedInbox(_inbox common.Address, _enabled bool) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.SetDelayedInbox(&_RollupAdminLogicTransitional.TransactOpts, _inbox, _enabled)
}

// SetInbox is a paid mutator transaction binding the contract method 0x53b60c4a.
//
// Solidity: function setInbox(address newInbox) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactor) SetInbox(opts *bind.TransactOpts, newInbox common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.contract.Transact(opts, "setInbox", newInbox)
}

// SetInbox is a paid mutator transaction binding the contract method 0x53b60c4a.
//
// Solidity: function setInbox(address newInbox) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) SetInbox(newInbox common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.SetInbox(&_RollupAdminLogicTransitional.TransactOpts, newInbox)
}

// SetInbox is a paid mutator transaction binding the contract method 0x53b60c4a.
//
// Solidity: function setInbox(address newInbox) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactorSession) SetInbox(newInbox common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.SetInbox(&_RollupAdminLogicTransitional.TransactOpts, newInbox)
}

// SetLoserStakeEscrow is a paid mutator transaction binding the contract method 0xfc8ffa03.
//
// Solidity: function setLoserStakeEscrow(address newLoserStakerEscrow) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactor) SetLoserStakeEscrow(opts *bind.TransactOpts, newLoserStakerEscrow common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.contract.Transact(opts, "setLoserStakeEscrow", newLoserStakerEscrow)
}

// SetLoserStakeEscrow is a paid mutator transaction binding the contract method 0xfc8ffa03.
//
// Solidity: function setLoserStakeEscrow(address newLoserStakerEscrow) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) SetLoserStakeEscrow(newLoserStakerEscrow common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.SetLoserStakeEscrow(&_RollupAdminLogicTransitional.TransactOpts, newLoserStakerEscrow)
}

// SetLoserStakeEscrow is a paid mutator transaction binding the contract method 0xfc8ffa03.
//
// Solidity: function setLoserStakeEscrow(address newLoserStakerEscrow) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactorSession) SetLoserStakeEscrow(newLoserStakerEscrow common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.SetLoserStakeEscrow(&_RollupAdminLogicTransitional.TransactOpts, newLoserStakerEscrow)
}

// SetMinimumAssertionPeriod is a paid mutator transaction binding the contract method 0x948d6588.
//
// Solidity: function setMinimumAssertionPeriod(uint256 newPeriod) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactor) SetMinimumAssertionPeriod(opts *bind.TransactOpts, newPeriod *big.Int) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.contract.Transact(opts, "setMinimumAssertionPeriod", newPeriod)
}

// SetMinimumAssertionPeriod is a paid mutator transaction binding the contract method 0x948d6588.
//
// Solidity: function setMinimumAssertionPeriod(uint256 newPeriod) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) SetMinimumAssertionPeriod(newPeriod *big.Int) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.SetMinimumAssertionPeriod(&_RollupAdminLogicTransitional.TransactOpts, newPeriod)
}

// SetMinimumAssertionPeriod is a paid mutator transaction binding the contract method 0x948d6588.
//
// Solidity: function setMinimumAssertionPeriod(uint256 newPeriod) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactorSession) SetMinimumAssertionPeriod(newPeriod *big.Int) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.SetMinimumAssertionPeriod(&_RollupAdminLogicTransitional.TransactOpts, newPeriod)
}

// SetOutbox is a paid mutator transaction binding the contract method 0xff204f3b.
//
// Solidity: function setOutbox(address _outbox) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactor) SetOutbox(opts *bind.TransactOpts, _outbox common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.contract.Transact(opts, "setOutbox", _outbox)
}

// SetOutbox is a paid mutator transaction binding the contract method 0xff204f3b.
//
// Solidity: function setOutbox(address _outbox) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) SetOutbox(_outbox common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.SetOutbox(&_RollupAdminLogicTransitional.TransactOpts, _outbox)
}

// SetOutbox is a paid mutator transaction binding the contract method 0xff204f3b.
//
// Solidity: function setOutbox(address _outbox) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactorSession) SetOutbox(_outbox common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.SetOutbox(&_RollupAdminLogicTransitional.TransactOpts, _outbox)
}

// SetOwner is a paid mutator transaction binding the contract method 0x13af4035.
//
// Solidity: function setOwner(address newOwner) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactor) SetOwner(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.contract.Transact(opts, "setOwner", newOwner)
}

// SetOwner is a paid mutator transaction binding the contract method 0x13af4035.
//
// Solidity: function setOwner(address newOwner) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) SetOwner(newOwner common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.SetOwner(&_RollupAdminLogicTransitional.TransactOpts, newOwner)
}

// SetOwner is a paid mutator transaction binding the contract method 0x13af4035.
//
// Solidity: function setOwner(address newOwner) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactorSession) SetOwner(newOwner common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.SetOwner(&_RollupAdminLogicTransitional.TransactOpts, newOwner)
}

// SetSequencerInbox is a paid mutator transaction binding the contract method 0x4f61f850.
//
// Solidity: function setSequencerInbox(address _sequencerInbox) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactor) SetSequencerInbox(opts *bind.TransactOpts, _sequencerInbox common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.contract.Transact(opts, "setSequencerInbox", _sequencerInbox)
}

// SetSequencerInbox is a paid mutator transaction binding the contract method 0x4f61f850.
//
// Solidity: function setSequencerInbox(address _sequencerInbox) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) SetSequencerInbox(_sequencerInbox common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.SetSequencerInbox(&_RollupAdminLogicTransitional.TransactOpts, _sequencerInbox)
}

// SetSequencerInbox is a paid mutator transaction binding the contract method 0x4f61f850.
//
// Solidity: function setSequencerInbox(address _sequencerInbox) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactorSession) SetSequencerInbox(_sequencerInbox common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.SetSequencerInbox(&_RollupAdminLogicTransitional.TransactOpts, _sequencerInbox)
}

// SetValidator is a paid mutator transaction binding the contract method 0xa3ffb772.
//
// Solidity: function setValidator(address[] _validator, bool[] _val) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactor) SetValidator(opts *bind.TransactOpts, _validator []common.Address, _val []bool) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.contract.Transact(opts, "setValidator", _validator, _val)
}

// SetValidator is a paid mutator transaction binding the contract method 0xa3ffb772.
//
// Solidity: function setValidator(address[] _validator, bool[] _val) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) SetValidator(_validator []common.Address, _val []bool) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.SetValidator(&_RollupAdminLogicTransitional.TransactOpts, _validator, _val)
}

// SetValidator is a paid mutator transaction binding the contract method 0xa3ffb772.
//
// Solidity: function setValidator(address[] _validator, bool[] _val) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactorSession) SetValidator(_validator []common.Address, _val []bool) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.SetValidator(&_RollupAdminLogicTransitional.TransactOpts, _validator, _val)
}

// SetValidatorAfkBlocks is a paid mutator transaction binding the contract method 0xf112cea3.
//
// Solidity: function setValidatorAfkBlocks(uint64 newAfkBlocks) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactor) SetValidatorAfkBlocks(opts *bind.TransactOpts, newAfkBlocks uint64) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.contract.Transact(opts, "setValidatorAfkBlocks", newAfkBlocks)
}

// SetValidatorAfkBlocks is a paid mutator transaction binding the contract method 0xf112cea3.
//
// Solidity: function setValidatorAfkBlocks(uint64 newAfkBlocks) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) SetValidatorAfkBlocks(newAfkBlocks uint64) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.SetValidatorAfkBlocks(&_RollupAdminLogicTransitional.TransactOpts, newAfkBlocks)
}

// SetValidatorAfkBlocks is a paid mutator transaction binding the contract method 0xf112cea3.
//
// Solidity: function setValidatorAfkBlocks(uint64 newAfkBlocks) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactorSession) SetValidatorAfkBlocks(newAfkBlocks uint64) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.SetValidatorAfkBlocks(&_RollupAdminLogicTransitional.TransactOpts, newAfkBlocks)
}

// SetValidatorWhitelistDisabled is a paid mutator transaction binding the contract method 0xa2b4f1d8.
//
// Solidity: function setValidatorWhitelistDisabled(bool _validatorWhitelistDisabled) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactor) SetValidatorWhitelistDisabled(opts *bind.TransactOpts, _validatorWhitelistDisabled bool) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.contract.Transact(opts, "setValidatorWhitelistDisabled", _validatorWhitelistDisabled)
}

// SetValidatorWhitelistDisabled is a paid mutator transaction binding the contract method 0xa2b4f1d8.
//
// Solidity: function setValidatorWhitelistDisabled(bool _validatorWhitelistDisabled) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) SetValidatorWhitelistDisabled(_validatorWhitelistDisabled bool) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.SetValidatorWhitelistDisabled(&_RollupAdminLogicTransitional.TransactOpts, _validatorWhitelistDisabled)
}

// SetValidatorWhitelistDisabled is a paid mutator transaction binding the contract method 0xa2b4f1d8.
//
// Solidity: function setValidatorWhitelistDisabled(bool _validatorWhitelistDisabled) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactorSession) SetValidatorWhitelistDisabled(_validatorWhitelistDisabled bool) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.SetValidatorWhitelistDisabled(&_RollupAdminLogicTransitional.TransactOpts, _validatorWhitelistDisabled)
}

// SetWasmModuleRoot is a paid mutator transaction binding the contract method 0x89384960.
//
// Solidity: function setWasmModuleRoot(bytes32 newWasmModuleRoot) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactor) SetWasmModuleRoot(opts *bind.TransactOpts, newWasmModuleRoot [32]byte) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.contract.Transact(opts, "setWasmModuleRoot", newWasmModuleRoot)
}

// SetWasmModuleRoot is a paid mutator transaction binding the contract method 0x89384960.
//
// Solidity: function setWasmModuleRoot(bytes32 newWasmModuleRoot) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) SetWasmModuleRoot(newWasmModuleRoot [32]byte) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.SetWasmModuleRoot(&_RollupAdminLogicTransitional.TransactOpts, newWasmModuleRoot)
}

// SetWasmModuleRoot is a paid mutator transaction binding the contract method 0x89384960.
//
// Solidity: function setWasmModuleRoot(bytes32 newWasmModuleRoot) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactorSession) SetWasmModuleRoot(newWasmModuleRoot [32]byte) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.SetWasmModuleRoot(&_RollupAdminLogicTransitional.TransactOpts, newWasmModuleRoot)
}

// UpgradeSecondaryTo is a paid mutator transaction binding the contract method 0x0d40a0fd.
//
// Solidity: function upgradeSecondaryTo(address newImplementation) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactor) UpgradeSecondaryTo(opts *bind.TransactOpts, newImplementation common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.contract.Transact(opts, "upgradeSecondaryTo", newImplementation)
}

// UpgradeSecondaryTo is a paid mutator transaction binding the contract method 0x0d40a0fd.
//
// Solidity: function upgradeSecondaryTo(address newImplementation) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) UpgradeSecondaryTo(newImplementation common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.UpgradeSecondaryTo(&_RollupAdminLogicTransitional.TransactOpts, newImplementation)
}

// UpgradeSecondaryTo is a paid mutator transaction binding the contract method 0x0d40a0fd.
//
// Solidity: function upgradeSecondaryTo(address newImplementation) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactorSession) UpgradeSecondaryTo(newImplementation common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.UpgradeSecondaryTo(&_RollupAdminLogicTransitional.TransactOpts, newImplementation)
}

// UpgradeSecondaryToAndCall is a paid mutator transaction binding the contract method 0x9846129a.
//
// Solidity: function upgradeSecondaryToAndCall(address newImplementation, bytes data) payable returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactor) UpgradeSecondaryToAndCall(opts *bind.TransactOpts, newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.contract.Transact(opts, "upgradeSecondaryToAndCall", newImplementation, data)
}

// UpgradeSecondaryToAndCall is a paid mutator transaction binding the contract method 0x9846129a.
//
// Solidity: function upgradeSecondaryToAndCall(address newImplementation, bytes data) payable returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) UpgradeSecondaryToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.UpgradeSecondaryToAndCall(&_RollupAdminLogicTransitional.TransactOpts, newImplementation, data)
}

// UpgradeSecondaryToAndCall is a paid mutator transaction binding the contract method 0x9846129a.
//
// Solidity: function upgradeSecondaryToAndCall(address newImplementation, bytes data) payable returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactorSession) UpgradeSecondaryToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.UpgradeSecondaryToAndCall(&_RollupAdminLogicTransitional.TransactOpts, newImplementation, data)
}

// UpgradeTo is a paid mutator transaction binding the contract method 0x3659cfe6.
//
// Solidity: function upgradeTo(address newImplementation) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactor) UpgradeTo(opts *bind.TransactOpts, newImplementation common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.contract.Transact(opts, "upgradeTo", newImplementation)
}

// UpgradeTo is a paid mutator transaction binding the contract method 0x3659cfe6.
//
// Solidity: function upgradeTo(address newImplementation) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) UpgradeTo(newImplementation common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.UpgradeTo(&_RollupAdminLogicTransitional.TransactOpts, newImplementation)
}

// UpgradeTo is a paid mutator transaction binding the contract method 0x3659cfe6.
//
// Solidity: function upgradeTo(address newImplementation) returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactorSession) UpgradeTo(newImplementation common.Address) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.UpgradeTo(&_RollupAdminLogicTransitional.TransactOpts, newImplementation)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactor) UpgradeToAndCall(opts *bind.TransactOpts, newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.contract.Transact(opts, "upgradeToAndCall", newImplementation, data)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalSession) UpgradeToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.UpgradeToAndCall(&_RollupAdminLogicTransitional.TransactOpts, newImplementation, data)
}

// UpgradeToAndCall is a paid mutator transaction binding the contract method 0x4f1ef286.
//
// Solidity: function upgradeToAndCall(address newImplementation, bytes data) payable returns()
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalTransactorSession) UpgradeToAndCall(newImplementation common.Address, data []byte) (*types.Transaction, error) {
	return _RollupAdminLogicTransitional.Contract.UpgradeToAndCall(&_RollupAdminLogicTransitional.TransactOpts, newImplementation, data)
}

// RollupAdminLogicTransitionalAdminChangedIterator is returned from FilterAdminChanged and is used to iterate over the raw logs and unpacked data for AdminChanged events raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalAdminChangedIterator struct {
	Event *RollupAdminLogicTransitionalAdminChanged // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupAdminLogicTransitionalAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupAdminLogicTransitionalAdminChanged)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupAdminLogicTransitionalAdminChanged)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupAdminLogicTransitionalAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupAdminLogicTransitionalAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupAdminLogicTransitionalAdminChanged represents a AdminChanged event raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalAdminChanged struct {
	PreviousAdmin common.Address
	NewAdmin      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterAdminChanged is a free log retrieval operation binding the contract event 0x7e644d79422f17c01e4894b5f4f588d331ebfa28653d42ae832dc59e38c9798f.
//
// Solidity: event AdminChanged(address previousAdmin, address newAdmin)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) FilterAdminChanged(opts *bind.FilterOpts) (*RollupAdminLogicTransitionalAdminChangedIterator, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.FilterLogs(opts, "AdminChanged")
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitionalAdminChangedIterator{contract: _RollupAdminLogicTransitional.contract, event: "AdminChanged", logs: logs, sub: sub}, nil
}

// WatchAdminChanged is a free log subscription operation binding the contract event 0x7e644d79422f17c01e4894b5f4f588d331ebfa28653d42ae832dc59e38c9798f.
//
// Solidity: event AdminChanged(address previousAdmin, address newAdmin)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) WatchAdminChanged(opts *bind.WatchOpts, sink chan<- *RollupAdminLogicTransitionalAdminChanged) (event.Subscription, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.WatchLogs(opts, "AdminChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupAdminLogicTransitionalAdminChanged)
				if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "AdminChanged", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseAdminChanged is a log parse operation binding the contract event 0x7e644d79422f17c01e4894b5f4f588d331ebfa28653d42ae832dc59e38c9798f.
//
// Solidity: event AdminChanged(address previousAdmin, address newAdmin)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) ParseAdminChanged(log types.Log) (*RollupAdminLogicTransitionalAdminChanged, error) {
	event := new(RollupAdminLogicTransitionalAdminChanged)
	if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "AdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupAdminLogicTransitionalAnyTrustFastConfirmerSetIterator is returned from FilterAnyTrustFastConfirmerSet and is used to iterate over the raw logs and unpacked data for AnyTrustFastConfirmerSet events raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalAnyTrustFastConfirmerSetIterator struct {
	Event *RollupAdminLogicTransitionalAnyTrustFastConfirmerSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupAdminLogicTransitionalAnyTrustFastConfirmerSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupAdminLogicTransitionalAnyTrustFastConfirmerSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupAdminLogicTransitionalAnyTrustFastConfirmerSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupAdminLogicTransitionalAnyTrustFastConfirmerSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupAdminLogicTransitionalAnyTrustFastConfirmerSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupAdminLogicTransitionalAnyTrustFastConfirmerSet represents a AnyTrustFastConfirmerSet event raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalAnyTrustFastConfirmerSet struct {
	AnyTrustFastConfirmer common.Address
	Raw                   types.Log // Blockchain specific contextual infos
}

// FilterAnyTrustFastConfirmerSet is a free log retrieval operation binding the contract event 0xd3ab4cbe1b6f519eb43f09ded17a12e81b811e297063ada2d65dddef5b612c7c.
//
// Solidity: event AnyTrustFastConfirmerSet(address anyTrustFastConfirmer)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) FilterAnyTrustFastConfirmerSet(opts *bind.FilterOpts) (*RollupAdminLogicTransitionalAnyTrustFastConfirmerSetIterator, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.FilterLogs(opts, "AnyTrustFastConfirmerSet")
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitionalAnyTrustFastConfirmerSetIterator{contract: _RollupAdminLogicTransitional.contract, event: "AnyTrustFastConfirmerSet", logs: logs, sub: sub}, nil
}

// WatchAnyTrustFastConfirmerSet is a free log subscription operation binding the contract event 0xd3ab4cbe1b6f519eb43f09ded17a12e81b811e297063ada2d65dddef5b612c7c.
//
// Solidity: event AnyTrustFastConfirmerSet(address anyTrustFastConfirmer)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) WatchAnyTrustFastConfirmerSet(opts *bind.WatchOpts, sink chan<- *RollupAdminLogicTransitionalAnyTrustFastConfirmerSet) (event.Subscription, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.WatchLogs(opts, "AnyTrustFastConfirmerSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupAdminLogicTransitionalAnyTrustFastConfirmerSet)
				if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "AnyTrustFastConfirmerSet", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseAnyTrustFastConfirmerSet is a log parse operation binding the contract event 0xd3ab4cbe1b6f519eb43f09ded17a12e81b811e297063ada2d65dddef5b612c7c.
//
// Solidity: event AnyTrustFastConfirmerSet(address anyTrustFastConfirmer)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) ParseAnyTrustFastConfirmerSet(log types.Log) (*RollupAdminLogicTransitionalAnyTrustFastConfirmerSet, error) {
	event := new(RollupAdminLogicTransitionalAnyTrustFastConfirmerSet)
	if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "AnyTrustFastConfirmerSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupAdminLogicTransitionalAssertionConfirmedIterator is returned from FilterAssertionConfirmed and is used to iterate over the raw logs and unpacked data for AssertionConfirmed events raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalAssertionConfirmedIterator struct {
	Event *RollupAdminLogicTransitionalAssertionConfirmed // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupAdminLogicTransitionalAssertionConfirmedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupAdminLogicTransitionalAssertionConfirmed)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupAdminLogicTransitionalAssertionConfirmed)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupAdminLogicTransitionalAssertionConfirmedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupAdminLogicTransitionalAssertionConfirmedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupAdminLogicTransitionalAssertionConfirmed represents a AssertionConfirmed event raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalAssertionConfirmed struct {
	AssertionHash [32]byte
	BlockHash     [32]byte
	SendRoot      [32]byte
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterAssertionConfirmed is a free log retrieval operation binding the contract event 0xfc42829b29c259a7370ab56c8f69fce23b5f351a9ce151da453281993ec0090c.
//
// Solidity: event AssertionConfirmed(bytes32 indexed assertionHash, bytes32 blockHash, bytes32 sendRoot)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) FilterAssertionConfirmed(opts *bind.FilterOpts, assertionHash [][32]byte) (*RollupAdminLogicTransitionalAssertionConfirmedIterator, error) {

	var assertionHashRule []interface{}
	for _, assertionHashItem := range assertionHash {
		assertionHashRule = append(assertionHashRule, assertionHashItem)
	}

	logs, sub, err := _RollupAdminLogicTransitional.contract.FilterLogs(opts, "AssertionConfirmed", assertionHashRule)
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitionalAssertionConfirmedIterator{contract: _RollupAdminLogicTransitional.contract, event: "AssertionConfirmed", logs: logs, sub: sub}, nil
}

// WatchAssertionConfirmed is a free log subscription operation binding the contract event 0xfc42829b29c259a7370ab56c8f69fce23b5f351a9ce151da453281993ec0090c.
//
// Solidity: event AssertionConfirmed(bytes32 indexed assertionHash, bytes32 blockHash, bytes32 sendRoot)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) WatchAssertionConfirmed(opts *bind.WatchOpts, sink chan<- *RollupAdminLogicTransitionalAssertionConfirmed, assertionHash [][32]byte) (event.Subscription, error) {

	var assertionHashRule []interface{}
	for _, assertionHashItem := range assertionHash {
		assertionHashRule = append(assertionHashRule, assertionHashItem)
	}

	logs, sub, err := _RollupAdminLogicTransitional.contract.WatchLogs(opts, "AssertionConfirmed", assertionHashRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupAdminLogicTransitionalAssertionConfirmed)
				if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "AssertionConfirmed", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseAssertionConfirmed is a log parse operation binding the contract event 0xfc42829b29c259a7370ab56c8f69fce23b5f351a9ce151da453281993ec0090c.
//
// Solidity: event AssertionConfirmed(bytes32 indexed assertionHash, bytes32 blockHash, bytes32 sendRoot)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) ParseAssertionConfirmed(log types.Log) (*RollupAdminLogicTransitionalAssertionConfirmed, error) {
	event := new(RollupAdminLogicTransitionalAssertionConfirmed)
	if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "AssertionConfirmed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupAdminLogicTransitionalAssertionCreatedIterator is returned from FilterAssertionCreated and is used to iterate over the raw logs and unpacked data for AssertionCreated events raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalAssertionCreatedIterator struct {
	Event *RollupAdminLogicTransitionalAssertionCreated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupAdminLogicTransitionalAssertionCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupAdminLogicTransitionalAssertionCreated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupAdminLogicTransitionalAssertionCreated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupAdminLogicTransitionalAssertionCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupAdminLogicTransitionalAssertionCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupAdminLogicTransitionalAssertionCreated represents a AssertionCreated event raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalAssertionCreated struct {
	AssertionHash              [32]byte
	ParentAssertionHash        [32]byte
	Assertion                  LegacyAssertionInputs
	AfterInboxBatchAcc         [32]byte
	TargetParentChainBlockHash [32]byte
	WasmModuleRoot             [32]byte
	RequiredStake              *big.Int
	ChallengeManager           common.Address
	ConfirmPeriodBlocks        uint64
	Raw                        types.Log // Blockchain specific contextual infos
}

// FilterAssertionCreated is a free log retrieval operation binding the contract event 0xb59d3830618879267e8336eefb56e7a24ea84e444d5472721e556ee7ec6729ec.
//
// Solidity: event AssertionCreated(bytes32 indexed assertionHash, bytes32 indexed parentAssertionHash, ((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 afterInboxBatchAcc, bytes32 targetParentChainBlockHash, bytes32 wasmModuleRoot, uint256 requiredStake, address challengeManager, uint64 confirmPeriodBlocks)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) FilterAssertionCreated(opts *bind.FilterOpts, assertionHash [][32]byte, parentAssertionHash [][32]byte) (*RollupAdminLogicTransitionalAssertionCreatedIterator, error) {

	var assertionHashRule []interface{}
	for _, assertionHashItem := range assertionHash {
		assertionHashRule = append(assertionHashRule, assertionHashItem)
	}
	var parentAssertionHashRule []interface{}
	for _, parentAssertionHashItem := range parentAssertionHash {
		parentAssertionHashRule = append(parentAssertionHashRule, parentAssertionHashItem)
	}

	logs, sub, err := _RollupAdminLogicTransitional.contract.FilterLogs(opts, "AssertionCreated", assertionHashRule, parentAssertionHashRule)
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitionalAssertionCreatedIterator{contract: _RollupAdminLogicTransitional.contract, event: "AssertionCreated", logs: logs, sub: sub}, nil
}

// WatchAssertionCreated is a free log subscription operation binding the contract event 0xb59d3830618879267e8336eefb56e7a24ea84e444d5472721e556ee7ec6729ec.
//
// Solidity: event AssertionCreated(bytes32 indexed assertionHash, bytes32 indexed parentAssertionHash, ((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 afterInboxBatchAcc, bytes32 targetParentChainBlockHash, bytes32 wasmModuleRoot, uint256 requiredStake, address challengeManager, uint64 confirmPeriodBlocks)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) WatchAssertionCreated(opts *bind.WatchOpts, sink chan<- *RollupAdminLogicTransitionalAssertionCreated, assertionHash [][32]byte, parentAssertionHash [][32]byte) (event.Subscription, error) {

	var assertionHashRule []interface{}
	for _, assertionHashItem := range assertionHash {
		assertionHashRule = append(assertionHashRule, assertionHashItem)
	}
	var parentAssertionHashRule []interface{}
	for _, parentAssertionHashItem := range parentAssertionHash {
		parentAssertionHashRule = append(parentAssertionHashRule, parentAssertionHashItem)
	}

	logs, sub, err := _RollupAdminLogicTransitional.contract.WatchLogs(opts, "AssertionCreated", assertionHashRule, parentAssertionHashRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupAdminLogicTransitionalAssertionCreated)
				if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "AssertionCreated", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseAssertionCreated is a log parse operation binding the contract event 0xb59d3830618879267e8336eefb56e7a24ea84e444d5472721e556ee7ec6729ec.
//
// Solidity: event AssertionCreated(bytes32 indexed assertionHash, bytes32 indexed parentAssertionHash, ((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 afterInboxBatchAcc, bytes32 targetParentChainBlockHash, bytes32 wasmModuleRoot, uint256 requiredStake, address challengeManager, uint64 confirmPeriodBlocks)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) ParseAssertionCreated(log types.Log) (*RollupAdminLogicTransitionalAssertionCreated, error) {
	event := new(RollupAdminLogicTransitionalAssertionCreated)
	if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "AssertionCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupAdminLogicTransitionalAssertionCreated0Iterator is returned from FilterAssertionCreated0 and is used to iterate over the raw logs and unpacked data for AssertionCreated0 events raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalAssertionCreated0Iterator struct {
	Event *RollupAdminLogicTransitionalAssertionCreated0 // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupAdminLogicTransitionalAssertionCreated0Iterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupAdminLogicTransitionalAssertionCreated0)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupAdminLogicTransitionalAssertionCreated0)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupAdminLogicTransitionalAssertionCreated0Iterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupAdminLogicTransitionalAssertionCreated0Iterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupAdminLogicTransitionalAssertionCreated0 represents a AssertionCreated0 event raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalAssertionCreated0 struct {
	AssertionHash              [32]byte
	ParentAssertionHash        [32]byte
	Assertion                  AssertionInputs
	AfterInboxBatchAcc         [32]byte
	TargetParentChainBlockHash [32]byte
	WasmModuleRoot             [32]byte
	RequiredStake              *big.Int
	ChallengeManager           common.Address
	ConfirmPeriodBlocks        uint64
	Raw                        types.Log // Blockchain specific contextual infos
}

// FilterAssertionCreated0 is a free log retrieval operation binding the contract event 0x696f7b9b169d9a1fff13668d9a4797e1db36c4adbb654ae44068c489081ecf2d.
//
// Solidity: event AssertionCreated(bytes32 indexed assertionHash, bytes32 indexed parentAssertionHash, ((bytes32,bytes32,(bytes32,uint256,address,uint64,bytes32)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 afterInboxBatchAcc, bytes32 targetParentChainBlockHash, bytes32 wasmModuleRoot, uint256 requiredStake, address challengeManager, uint64 confirmPeriodBlocks)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) FilterAssertionCreated0(opts *bind.FilterOpts, assertionHash [][32]byte, parentAssertionHash [][32]byte) (*RollupAdminLogicTransitionalAssertionCreated0Iterator, error) {

	var assertionHashRule []interface{}
	for _, assertionHashItem := range assertionHash {
		assertionHashRule = append(assertionHashRule, assertionHashItem)
	}
	var parentAssertionHashRule []interface{}
	for _, parentAssertionHashItem := range parentAssertionHash {
		parentAssertionHashRule = append(parentAssertionHashRule, parentAssertionHashItem)
	}

	logs, sub, err := _RollupAdminLogicTransitional.contract.FilterLogs(opts, "AssertionCreated0", assertionHashRule, parentAssertionHashRule)
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitionalAssertionCreated0Iterator{contract: _RollupAdminLogicTransitional.contract, event: "AssertionCreated0", logs: logs, sub: sub}, nil
}

// WatchAssertionCreated0 is a free log subscription operation binding the contract event 0x696f7b9b169d9a1fff13668d9a4797e1db36c4adbb654ae44068c489081ecf2d.
//
// Solidity: event AssertionCreated(bytes32 indexed assertionHash, bytes32 indexed parentAssertionHash, ((bytes32,bytes32,(bytes32,uint256,address,uint64,bytes32)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 afterInboxBatchAcc, bytes32 targetParentChainBlockHash, bytes32 wasmModuleRoot, uint256 requiredStake, address challengeManager, uint64 confirmPeriodBlocks)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) WatchAssertionCreated0(opts *bind.WatchOpts, sink chan<- *RollupAdminLogicTransitionalAssertionCreated0, assertionHash [][32]byte, parentAssertionHash [][32]byte) (event.Subscription, error) {

	var assertionHashRule []interface{}
	for _, assertionHashItem := range assertionHash {
		assertionHashRule = append(assertionHashRule, assertionHashItem)
	}
	var parentAssertionHashRule []interface{}
	for _, parentAssertionHashItem := range parentAssertionHash {
		parentAssertionHashRule = append(parentAssertionHashRule, parentAssertionHashItem)
	}

	logs, sub, err := _RollupAdminLogicTransitional.contract.WatchLogs(opts, "AssertionCreated0", assertionHashRule, parentAssertionHashRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupAdminLogicTransitionalAssertionCreated0)
				if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "AssertionCreated0", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseAssertionCreated0 is a log parse operation binding the contract event 0x696f7b9b169d9a1fff13668d9a4797e1db36c4adbb654ae44068c489081ecf2d.
//
// Solidity: event AssertionCreated(bytes32 indexed assertionHash, bytes32 indexed parentAssertionHash, ((bytes32,bytes32,(bytes32,uint256,address,uint64,bytes32)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 afterInboxBatchAcc, bytes32 targetParentChainBlockHash, bytes32 wasmModuleRoot, uint256 requiredStake, address challengeManager, uint64 confirmPeriodBlocks)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) ParseAssertionCreated0(log types.Log) (*RollupAdminLogicTransitionalAssertionCreated0, error) {
	event := new(RollupAdminLogicTransitionalAssertionCreated0)
	if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "AssertionCreated0", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupAdminLogicTransitionalAssertionForceConfirmedIterator is returned from FilterAssertionForceConfirmed and is used to iterate over the raw logs and unpacked data for AssertionForceConfirmed events raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalAssertionForceConfirmedIterator struct {
	Event *RollupAdminLogicTransitionalAssertionForceConfirmed // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupAdminLogicTransitionalAssertionForceConfirmedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupAdminLogicTransitionalAssertionForceConfirmed)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupAdminLogicTransitionalAssertionForceConfirmed)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupAdminLogicTransitionalAssertionForceConfirmedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupAdminLogicTransitionalAssertionForceConfirmedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupAdminLogicTransitionalAssertionForceConfirmed represents a AssertionForceConfirmed event raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalAssertionForceConfirmed struct {
	AssertionHash [32]byte
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterAssertionForceConfirmed is a free log retrieval operation binding the contract event 0x0ef6ac64bd6b0fa95ed37aa19a1b16613fb89e2269c92639a9d516a64fea4938.
//
// Solidity: event AssertionForceConfirmed(bytes32 indexed assertionHash)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) FilterAssertionForceConfirmed(opts *bind.FilterOpts, assertionHash [][32]byte) (*RollupAdminLogicTransitionalAssertionForceConfirmedIterator, error) {

	var assertionHashRule []interface{}
	for _, assertionHashItem := range assertionHash {
		assertionHashRule = append(assertionHashRule, assertionHashItem)
	}

	logs, sub, err := _RollupAdminLogicTransitional.contract.FilterLogs(opts, "AssertionForceConfirmed", assertionHashRule)
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitionalAssertionForceConfirmedIterator{contract: _RollupAdminLogicTransitional.contract, event: "AssertionForceConfirmed", logs: logs, sub: sub}, nil
}

// WatchAssertionForceConfirmed is a free log subscription operation binding the contract event 0x0ef6ac64bd6b0fa95ed37aa19a1b16613fb89e2269c92639a9d516a64fea4938.
//
// Solidity: event AssertionForceConfirmed(bytes32 indexed assertionHash)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) WatchAssertionForceConfirmed(opts *bind.WatchOpts, sink chan<- *RollupAdminLogicTransitionalAssertionForceConfirmed, assertionHash [][32]byte) (event.Subscription, error) {

	var assertionHashRule []interface{}
	for _, assertionHashItem := range assertionHash {
		assertionHashRule = append(assertionHashRule, assertionHashItem)
	}

	logs, sub, err := _RollupAdminLogicTransitional.contract.WatchLogs(opts, "AssertionForceConfirmed", assertionHashRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupAdminLogicTransitionalAssertionForceConfirmed)
				if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "AssertionForceConfirmed", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseAssertionForceConfirmed is a log parse operation binding the contract event 0x0ef6ac64bd6b0fa95ed37aa19a1b16613fb89e2269c92639a9d516a64fea4938.
//
// Solidity: event AssertionForceConfirmed(bytes32 indexed assertionHash)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) ParseAssertionForceConfirmed(log types.Log) (*RollupAdminLogicTransitionalAssertionForceConfirmed, error) {
	event := new(RollupAdminLogicTransitionalAssertionForceConfirmed)
	if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "AssertionForceConfirmed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupAdminLogicTransitionalAssertionForceCreatedIterator is returned from FilterAssertionForceCreated and is used to iterate over the raw logs and unpacked data for AssertionForceCreated events raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalAssertionForceCreatedIterator struct {
	Event *RollupAdminLogicTransitionalAssertionForceCreated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupAdminLogicTransitionalAssertionForceCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupAdminLogicTransitionalAssertionForceCreated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupAdminLogicTransitionalAssertionForceCreated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupAdminLogicTransitionalAssertionForceCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupAdminLogicTransitionalAssertionForceCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupAdminLogicTransitionalAssertionForceCreated represents a AssertionForceCreated event raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalAssertionForceCreated struct {
	AssertionHash [32]byte
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterAssertionForceCreated is a free log retrieval operation binding the contract event 0xe5256bb4fdac498ff91fac1e162648b613c54eae8e784a5e73ca9ffcb0a08a6e.
//
// Solidity: event AssertionForceCreated(bytes32 indexed assertionHash)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) FilterAssertionForceCreated(opts *bind.FilterOpts, assertionHash [][32]byte) (*RollupAdminLogicTransitionalAssertionForceCreatedIterator, error) {

	var assertionHashRule []interface{}
	for _, assertionHashItem := range assertionHash {
		assertionHashRule = append(assertionHashRule, assertionHashItem)
	}

	logs, sub, err := _RollupAdminLogicTransitional.contract.FilterLogs(opts, "AssertionForceCreated", assertionHashRule)
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitionalAssertionForceCreatedIterator{contract: _RollupAdminLogicTransitional.contract, event: "AssertionForceCreated", logs: logs, sub: sub}, nil
}

// WatchAssertionForceCreated is a free log subscription operation binding the contract event 0xe5256bb4fdac498ff91fac1e162648b613c54eae8e784a5e73ca9ffcb0a08a6e.
//
// Solidity: event AssertionForceCreated(bytes32 indexed assertionHash)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) WatchAssertionForceCreated(opts *bind.WatchOpts, sink chan<- *RollupAdminLogicTransitionalAssertionForceCreated, assertionHash [][32]byte) (event.Subscription, error) {

	var assertionHashRule []interface{}
	for _, assertionHashItem := range assertionHash {
		assertionHashRule = append(assertionHashRule, assertionHashItem)
	}

	logs, sub, err := _RollupAdminLogicTransitional.contract.WatchLogs(opts, "AssertionForceCreated", assertionHashRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupAdminLogicTransitionalAssertionForceCreated)
				if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "AssertionForceCreated", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseAssertionForceCreated is a log parse operation binding the contract event 0xe5256bb4fdac498ff91fac1e162648b613c54eae8e784a5e73ca9ffcb0a08a6e.
//
// Solidity: event AssertionForceCreated(bytes32 indexed assertionHash)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) ParseAssertionForceCreated(log types.Log) (*RollupAdminLogicTransitionalAssertionForceCreated, error) {
	event := new(RollupAdminLogicTransitionalAssertionForceCreated)
	if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "AssertionForceCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupAdminLogicTransitionalBaseStakeSetIterator is returned from FilterBaseStakeSet and is used to iterate over the raw logs and unpacked data for BaseStakeSet events raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalBaseStakeSetIterator struct {
	Event *RollupAdminLogicTransitionalBaseStakeSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupAdminLogicTransitionalBaseStakeSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupAdminLogicTransitionalBaseStakeSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupAdminLogicTransitionalBaseStakeSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupAdminLogicTransitionalBaseStakeSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupAdminLogicTransitionalBaseStakeSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupAdminLogicTransitionalBaseStakeSet represents a BaseStakeSet event raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalBaseStakeSet struct {
	NewBaseStake *big.Int
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterBaseStakeSet is a free log retrieval operation binding the contract event 0x54404e5f5326112dad416747228f2fcd704e702c56bf0673ce7e531108e07c1b.
//
// Solidity: event BaseStakeSet(uint256 newBaseStake)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) FilterBaseStakeSet(opts *bind.FilterOpts) (*RollupAdminLogicTransitionalBaseStakeSetIterator, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.FilterLogs(opts, "BaseStakeSet")
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitionalBaseStakeSetIterator{contract: _RollupAdminLogicTransitional.contract, event: "BaseStakeSet", logs: logs, sub: sub}, nil
}

// WatchBaseStakeSet is a free log subscription operation binding the contract event 0x54404e5f5326112dad416747228f2fcd704e702c56bf0673ce7e531108e07c1b.
//
// Solidity: event BaseStakeSet(uint256 newBaseStake)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) WatchBaseStakeSet(opts *bind.WatchOpts, sink chan<- *RollupAdminLogicTransitionalBaseStakeSet) (event.Subscription, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.WatchLogs(opts, "BaseStakeSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupAdminLogicTransitionalBaseStakeSet)
				if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "BaseStakeSet", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseBaseStakeSet is a log parse operation binding the contract event 0x54404e5f5326112dad416747228f2fcd704e702c56bf0673ce7e531108e07c1b.
//
// Solidity: event BaseStakeSet(uint256 newBaseStake)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) ParseBaseStakeSet(log types.Log) (*RollupAdminLogicTransitionalBaseStakeSet, error) {
	event := new(RollupAdminLogicTransitionalBaseStakeSet)
	if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "BaseStakeSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupAdminLogicTransitionalBeaconUpgradedIterator is returned from FilterBeaconUpgraded and is used to iterate over the raw logs and unpacked data for BeaconUpgraded events raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalBeaconUpgradedIterator struct {
	Event *RollupAdminLogicTransitionalBeaconUpgraded // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupAdminLogicTransitionalBeaconUpgradedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupAdminLogicTransitionalBeaconUpgraded)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupAdminLogicTransitionalBeaconUpgraded)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupAdminLogicTransitionalBeaconUpgradedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupAdminLogicTransitionalBeaconUpgradedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupAdminLogicTransitionalBeaconUpgraded represents a BeaconUpgraded event raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalBeaconUpgraded struct {
	Beacon common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterBeaconUpgraded is a free log retrieval operation binding the contract event 0x1cf3b03a6cf19fa2baba4df148e9dcabedea7f8a5c07840e207e5c089be95d3e.
//
// Solidity: event BeaconUpgraded(address indexed beacon)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) FilterBeaconUpgraded(opts *bind.FilterOpts, beacon []common.Address) (*RollupAdminLogicTransitionalBeaconUpgradedIterator, error) {

	var beaconRule []interface{}
	for _, beaconItem := range beacon {
		beaconRule = append(beaconRule, beaconItem)
	}

	logs, sub, err := _RollupAdminLogicTransitional.contract.FilterLogs(opts, "BeaconUpgraded", beaconRule)
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitionalBeaconUpgradedIterator{contract: _RollupAdminLogicTransitional.contract, event: "BeaconUpgraded", logs: logs, sub: sub}, nil
}

// WatchBeaconUpgraded is a free log subscription operation binding the contract event 0x1cf3b03a6cf19fa2baba4df148e9dcabedea7f8a5c07840e207e5c089be95d3e.
//
// Solidity: event BeaconUpgraded(address indexed beacon)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) WatchBeaconUpgraded(opts *bind.WatchOpts, sink chan<- *RollupAdminLogicTransitionalBeaconUpgraded, beacon []common.Address) (event.Subscription, error) {

	var beaconRule []interface{}
	for _, beaconItem := range beacon {
		beaconRule = append(beaconRule, beaconItem)
	}

	logs, sub, err := _RollupAdminLogicTransitional.contract.WatchLogs(opts, "BeaconUpgraded", beaconRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupAdminLogicTransitionalBeaconUpgraded)
				if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "BeaconUpgraded", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseBeaconUpgraded is a log parse operation binding the contract event 0x1cf3b03a6cf19fa2baba4df148e9dcabedea7f8a5c07840e207e5c089be95d3e.
//
// Solidity: event BeaconUpgraded(address indexed beacon)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) ParseBeaconUpgraded(log types.Log) (*RollupAdminLogicTransitionalBeaconUpgraded, error) {
	event := new(RollupAdminLogicTransitionalBeaconUpgraded)
	if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "BeaconUpgraded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupAdminLogicTransitionalChallengeManagerSetIterator is returned from FilterChallengeManagerSet and is used to iterate over the raw logs and unpacked data for ChallengeManagerSet events raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalChallengeManagerSetIterator struct {
	Event *RollupAdminLogicTransitionalChallengeManagerSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupAdminLogicTransitionalChallengeManagerSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupAdminLogicTransitionalChallengeManagerSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupAdminLogicTransitionalChallengeManagerSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupAdminLogicTransitionalChallengeManagerSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupAdminLogicTransitionalChallengeManagerSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupAdminLogicTransitionalChallengeManagerSet represents a ChallengeManagerSet event raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalChallengeManagerSet struct {
	ChallengeManager common.Address
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterChallengeManagerSet is a free log retrieval operation binding the contract event 0xe86d63ef871123954e3c79261a2ad29d42552412045093f9e7f3ba09a4598742.
//
// Solidity: event ChallengeManagerSet(address challengeManager)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) FilterChallengeManagerSet(opts *bind.FilterOpts) (*RollupAdminLogicTransitionalChallengeManagerSetIterator, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.FilterLogs(opts, "ChallengeManagerSet")
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitionalChallengeManagerSetIterator{contract: _RollupAdminLogicTransitional.contract, event: "ChallengeManagerSet", logs: logs, sub: sub}, nil
}

// WatchChallengeManagerSet is a free log subscription operation binding the contract event 0xe86d63ef871123954e3c79261a2ad29d42552412045093f9e7f3ba09a4598742.
//
// Solidity: event ChallengeManagerSet(address challengeManager)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) WatchChallengeManagerSet(opts *bind.WatchOpts, sink chan<- *RollupAdminLogicTransitionalChallengeManagerSet) (event.Subscription, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.WatchLogs(opts, "ChallengeManagerSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupAdminLogicTransitionalChallengeManagerSet)
				if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "ChallengeManagerSet", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseChallengeManagerSet is a log parse operation binding the contract event 0xe86d63ef871123954e3c79261a2ad29d42552412045093f9e7f3ba09a4598742.
//
// Solidity: event ChallengeManagerSet(address challengeManager)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) ParseChallengeManagerSet(log types.Log) (*RollupAdminLogicTransitionalChallengeManagerSet, error) {
	event := new(RollupAdminLogicTransitionalChallengeManagerSet)
	if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "ChallengeManagerSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupAdminLogicTransitionalConfirmPeriodBlocksSetIterator is returned from FilterConfirmPeriodBlocksSet and is used to iterate over the raw logs and unpacked data for ConfirmPeriodBlocksSet events raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalConfirmPeriodBlocksSetIterator struct {
	Event *RollupAdminLogicTransitionalConfirmPeriodBlocksSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupAdminLogicTransitionalConfirmPeriodBlocksSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupAdminLogicTransitionalConfirmPeriodBlocksSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupAdminLogicTransitionalConfirmPeriodBlocksSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupAdminLogicTransitionalConfirmPeriodBlocksSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupAdminLogicTransitionalConfirmPeriodBlocksSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupAdminLogicTransitionalConfirmPeriodBlocksSet represents a ConfirmPeriodBlocksSet event raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalConfirmPeriodBlocksSet struct {
	NewConfirmPeriod uint64
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterConfirmPeriodBlocksSet is a free log retrieval operation binding the contract event 0xa65727a75a71361b541984b5db16e2bd4a6a013f072fe8bb097eafd3844b7697.
//
// Solidity: event ConfirmPeriodBlocksSet(uint64 newConfirmPeriod)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) FilterConfirmPeriodBlocksSet(opts *bind.FilterOpts) (*RollupAdminLogicTransitionalConfirmPeriodBlocksSetIterator, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.FilterLogs(opts, "ConfirmPeriodBlocksSet")
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitionalConfirmPeriodBlocksSetIterator{contract: _RollupAdminLogicTransitional.contract, event: "ConfirmPeriodBlocksSet", logs: logs, sub: sub}, nil
}

// WatchConfirmPeriodBlocksSet is a free log subscription operation binding the contract event 0xa65727a75a71361b541984b5db16e2bd4a6a013f072fe8bb097eafd3844b7697.
//
// Solidity: event ConfirmPeriodBlocksSet(uint64 newConfirmPeriod)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) WatchConfirmPeriodBlocksSet(opts *bind.WatchOpts, sink chan<- *RollupAdminLogicTransitionalConfirmPeriodBlocksSet) (event.Subscription, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.WatchLogs(opts, "ConfirmPeriodBlocksSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupAdminLogicTransitionalConfirmPeriodBlocksSet)
				if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "ConfirmPeriodBlocksSet", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseConfirmPeriodBlocksSet is a log parse operation binding the contract event 0xa65727a75a71361b541984b5db16e2bd4a6a013f072fe8bb097eafd3844b7697.
//
// Solidity: event ConfirmPeriodBlocksSet(uint64 newConfirmPeriod)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) ParseConfirmPeriodBlocksSet(log types.Log) (*RollupAdminLogicTransitionalConfirmPeriodBlocksSet, error) {
	event := new(RollupAdminLogicTransitionalConfirmPeriodBlocksSet)
	if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "ConfirmPeriodBlocksSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupAdminLogicTransitionalDelayedInboxSetIterator is returned from FilterDelayedInboxSet and is used to iterate over the raw logs and unpacked data for DelayedInboxSet events raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalDelayedInboxSetIterator struct {
	Event *RollupAdminLogicTransitionalDelayedInboxSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupAdminLogicTransitionalDelayedInboxSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupAdminLogicTransitionalDelayedInboxSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupAdminLogicTransitionalDelayedInboxSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupAdminLogicTransitionalDelayedInboxSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupAdminLogicTransitionalDelayedInboxSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupAdminLogicTransitionalDelayedInboxSet represents a DelayedInboxSet event raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalDelayedInboxSet struct {
	Inbox   common.Address
	Enabled bool
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterDelayedInboxSet is a free log retrieval operation binding the contract event 0xce7e7eac3fe4e3d77ad155523b4ddb4446965e38cbc7c8a484bb82dc817637ef.
//
// Solidity: event DelayedInboxSet(address inbox, bool enabled)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) FilterDelayedInboxSet(opts *bind.FilterOpts) (*RollupAdminLogicTransitionalDelayedInboxSetIterator, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.FilterLogs(opts, "DelayedInboxSet")
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitionalDelayedInboxSetIterator{contract: _RollupAdminLogicTransitional.contract, event: "DelayedInboxSet", logs: logs, sub: sub}, nil
}

// WatchDelayedInboxSet is a free log subscription operation binding the contract event 0xce7e7eac3fe4e3d77ad155523b4ddb4446965e38cbc7c8a484bb82dc817637ef.
//
// Solidity: event DelayedInboxSet(address inbox, bool enabled)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) WatchDelayedInboxSet(opts *bind.WatchOpts, sink chan<- *RollupAdminLogicTransitionalDelayedInboxSet) (event.Subscription, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.WatchLogs(opts, "DelayedInboxSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupAdminLogicTransitionalDelayedInboxSet)
				if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "DelayedInboxSet", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseDelayedInboxSet is a log parse operation binding the contract event 0xce7e7eac3fe4e3d77ad155523b4ddb4446965e38cbc7c8a484bb82dc817637ef.
//
// Solidity: event DelayedInboxSet(address inbox, bool enabled)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) ParseDelayedInboxSet(log types.Log) (*RollupAdminLogicTransitionalDelayedInboxSet, error) {
	event := new(RollupAdminLogicTransitionalDelayedInboxSet)
	if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "DelayedInboxSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupAdminLogicTransitionalInboxSetIterator is returned from FilterInboxSet and is used to iterate over the raw logs and unpacked data for InboxSet events raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalInboxSetIterator struct {
	Event *RollupAdminLogicTransitionalInboxSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupAdminLogicTransitionalInboxSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupAdminLogicTransitionalInboxSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupAdminLogicTransitionalInboxSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupAdminLogicTransitionalInboxSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupAdminLogicTransitionalInboxSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupAdminLogicTransitionalInboxSet represents a InboxSet event raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalInboxSet struct {
	Inbox common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterInboxSet is a free log retrieval operation binding the contract event 0x9cf43f86b7edba7593cadbd304522caa8a94db8ec03e204762b19c6955f2c345.
//
// Solidity: event InboxSet(address inbox)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) FilterInboxSet(opts *bind.FilterOpts) (*RollupAdminLogicTransitionalInboxSetIterator, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.FilterLogs(opts, "InboxSet")
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitionalInboxSetIterator{contract: _RollupAdminLogicTransitional.contract, event: "InboxSet", logs: logs, sub: sub}, nil
}

// WatchInboxSet is a free log subscription operation binding the contract event 0x9cf43f86b7edba7593cadbd304522caa8a94db8ec03e204762b19c6955f2c345.
//
// Solidity: event InboxSet(address inbox)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) WatchInboxSet(opts *bind.WatchOpts, sink chan<- *RollupAdminLogicTransitionalInboxSet) (event.Subscription, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.WatchLogs(opts, "InboxSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupAdminLogicTransitionalInboxSet)
				if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "InboxSet", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseInboxSet is a log parse operation binding the contract event 0x9cf43f86b7edba7593cadbd304522caa8a94db8ec03e204762b19c6955f2c345.
//
// Solidity: event InboxSet(address inbox)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) ParseInboxSet(log types.Log) (*RollupAdminLogicTransitionalInboxSet, error) {
	event := new(RollupAdminLogicTransitionalInboxSet)
	if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "InboxSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupAdminLogicTransitionalInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalInitializedIterator struct {
	Event *RollupAdminLogicTransitionalInitialized // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupAdminLogicTransitionalInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupAdminLogicTransitionalInitialized)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupAdminLogicTransitionalInitialized)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupAdminLogicTransitionalInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupAdminLogicTransitionalInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupAdminLogicTransitionalInitialized represents a Initialized event raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalInitialized struct {
	Version uint8
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) FilterInitialized(opts *bind.FilterOpts) (*RollupAdminLogicTransitionalInitializedIterator, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitionalInitializedIterator{contract: _RollupAdminLogicTransitional.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *RollupAdminLogicTransitionalInitialized) (event.Subscription, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupAdminLogicTransitionalInitialized)
				if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "Initialized", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseInitialized is a log parse operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) ParseInitialized(log types.Log) (*RollupAdminLogicTransitionalInitialized, error) {
	event := new(RollupAdminLogicTransitionalInitialized)
	if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupAdminLogicTransitionalLoserStakeEscrowSetIterator is returned from FilterLoserStakeEscrowSet and is used to iterate over the raw logs and unpacked data for LoserStakeEscrowSet events raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalLoserStakeEscrowSetIterator struct {
	Event *RollupAdminLogicTransitionalLoserStakeEscrowSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupAdminLogicTransitionalLoserStakeEscrowSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupAdminLogicTransitionalLoserStakeEscrowSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupAdminLogicTransitionalLoserStakeEscrowSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupAdminLogicTransitionalLoserStakeEscrowSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupAdminLogicTransitionalLoserStakeEscrowSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupAdminLogicTransitionalLoserStakeEscrowSet represents a LoserStakeEscrowSet event raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalLoserStakeEscrowSet struct {
	NewLoserStakerEscrow common.Address
	Raw                  types.Log // Blockchain specific contextual infos
}

// FilterLoserStakeEscrowSet is a free log retrieval operation binding the contract event 0x0b0f78bec1daf434a03f0d26fd75936a5391ef694a7ce32a964a316f40b530dd.
//
// Solidity: event LoserStakeEscrowSet(address newLoserStakerEscrow)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) FilterLoserStakeEscrowSet(opts *bind.FilterOpts) (*RollupAdminLogicTransitionalLoserStakeEscrowSetIterator, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.FilterLogs(opts, "LoserStakeEscrowSet")
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitionalLoserStakeEscrowSetIterator{contract: _RollupAdminLogicTransitional.contract, event: "LoserStakeEscrowSet", logs: logs, sub: sub}, nil
}

// WatchLoserStakeEscrowSet is a free log subscription operation binding the contract event 0x0b0f78bec1daf434a03f0d26fd75936a5391ef694a7ce32a964a316f40b530dd.
//
// Solidity: event LoserStakeEscrowSet(address newLoserStakerEscrow)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) WatchLoserStakeEscrowSet(opts *bind.WatchOpts, sink chan<- *RollupAdminLogicTransitionalLoserStakeEscrowSet) (event.Subscription, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.WatchLogs(opts, "LoserStakeEscrowSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupAdminLogicTransitionalLoserStakeEscrowSet)
				if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "LoserStakeEscrowSet", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseLoserStakeEscrowSet is a log parse operation binding the contract event 0x0b0f78bec1daf434a03f0d26fd75936a5391ef694a7ce32a964a316f40b530dd.
//
// Solidity: event LoserStakeEscrowSet(address newLoserStakerEscrow)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) ParseLoserStakeEscrowSet(log types.Log) (*RollupAdminLogicTransitionalLoserStakeEscrowSet, error) {
	event := new(RollupAdminLogicTransitionalLoserStakeEscrowSet)
	if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "LoserStakeEscrowSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupAdminLogicTransitionalMinimumAssertionPeriodSetIterator is returned from FilterMinimumAssertionPeriodSet and is used to iterate over the raw logs and unpacked data for MinimumAssertionPeriodSet events raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalMinimumAssertionPeriodSetIterator struct {
	Event *RollupAdminLogicTransitionalMinimumAssertionPeriodSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupAdminLogicTransitionalMinimumAssertionPeriodSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupAdminLogicTransitionalMinimumAssertionPeriodSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupAdminLogicTransitionalMinimumAssertionPeriodSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupAdminLogicTransitionalMinimumAssertionPeriodSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupAdminLogicTransitionalMinimumAssertionPeriodSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupAdminLogicTransitionalMinimumAssertionPeriodSet represents a MinimumAssertionPeriodSet event raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalMinimumAssertionPeriodSet struct {
	NewPeriod *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterMinimumAssertionPeriodSet is a free log retrieval operation binding the contract event 0x238dc443e1da4236615831e66e5dd5ed97848f0eec72bcb57efa87438fca6873.
//
// Solidity: event MinimumAssertionPeriodSet(uint256 newPeriod)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) FilterMinimumAssertionPeriodSet(opts *bind.FilterOpts) (*RollupAdminLogicTransitionalMinimumAssertionPeriodSetIterator, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.FilterLogs(opts, "MinimumAssertionPeriodSet")
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitionalMinimumAssertionPeriodSetIterator{contract: _RollupAdminLogicTransitional.contract, event: "MinimumAssertionPeriodSet", logs: logs, sub: sub}, nil
}

// WatchMinimumAssertionPeriodSet is a free log subscription operation binding the contract event 0x238dc443e1da4236615831e66e5dd5ed97848f0eec72bcb57efa87438fca6873.
//
// Solidity: event MinimumAssertionPeriodSet(uint256 newPeriod)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) WatchMinimumAssertionPeriodSet(opts *bind.WatchOpts, sink chan<- *RollupAdminLogicTransitionalMinimumAssertionPeriodSet) (event.Subscription, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.WatchLogs(opts, "MinimumAssertionPeriodSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupAdminLogicTransitionalMinimumAssertionPeriodSet)
				if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "MinimumAssertionPeriodSet", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseMinimumAssertionPeriodSet is a log parse operation binding the contract event 0x238dc443e1da4236615831e66e5dd5ed97848f0eec72bcb57efa87438fca6873.
//
// Solidity: event MinimumAssertionPeriodSet(uint256 newPeriod)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) ParseMinimumAssertionPeriodSet(log types.Log) (*RollupAdminLogicTransitionalMinimumAssertionPeriodSet, error) {
	event := new(RollupAdminLogicTransitionalMinimumAssertionPeriodSet)
	if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "MinimumAssertionPeriodSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupAdminLogicTransitionalOldOutboxRemovedIterator is returned from FilterOldOutboxRemoved and is used to iterate over the raw logs and unpacked data for OldOutboxRemoved events raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalOldOutboxRemovedIterator struct {
	Event *RollupAdminLogicTransitionalOldOutboxRemoved // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupAdminLogicTransitionalOldOutboxRemovedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupAdminLogicTransitionalOldOutboxRemoved)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupAdminLogicTransitionalOldOutboxRemoved)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupAdminLogicTransitionalOldOutboxRemovedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupAdminLogicTransitionalOldOutboxRemovedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupAdminLogicTransitionalOldOutboxRemoved represents a OldOutboxRemoved event raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalOldOutboxRemoved struct {
	Outbox common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterOldOutboxRemoved is a free log retrieval operation binding the contract event 0xfe29ae11ccc2c860bf49dbf67ca96fa1db99cb935b0a7c02e3fad38ea80d6c25.
//
// Solidity: event OldOutboxRemoved(address outbox)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) FilterOldOutboxRemoved(opts *bind.FilterOpts) (*RollupAdminLogicTransitionalOldOutboxRemovedIterator, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.FilterLogs(opts, "OldOutboxRemoved")
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitionalOldOutboxRemovedIterator{contract: _RollupAdminLogicTransitional.contract, event: "OldOutboxRemoved", logs: logs, sub: sub}, nil
}

// WatchOldOutboxRemoved is a free log subscription operation binding the contract event 0xfe29ae11ccc2c860bf49dbf67ca96fa1db99cb935b0a7c02e3fad38ea80d6c25.
//
// Solidity: event OldOutboxRemoved(address outbox)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) WatchOldOutboxRemoved(opts *bind.WatchOpts, sink chan<- *RollupAdminLogicTransitionalOldOutboxRemoved) (event.Subscription, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.WatchLogs(opts, "OldOutboxRemoved")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupAdminLogicTransitionalOldOutboxRemoved)
				if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "OldOutboxRemoved", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOldOutboxRemoved is a log parse operation binding the contract event 0xfe29ae11ccc2c860bf49dbf67ca96fa1db99cb935b0a7c02e3fad38ea80d6c25.
//
// Solidity: event OldOutboxRemoved(address outbox)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) ParseOldOutboxRemoved(log types.Log) (*RollupAdminLogicTransitionalOldOutboxRemoved, error) {
	event := new(RollupAdminLogicTransitionalOldOutboxRemoved)
	if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "OldOutboxRemoved", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupAdminLogicTransitionalOutboxSetIterator is returned from FilterOutboxSet and is used to iterate over the raw logs and unpacked data for OutboxSet events raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalOutboxSetIterator struct {
	Event *RollupAdminLogicTransitionalOutboxSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupAdminLogicTransitionalOutboxSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupAdminLogicTransitionalOutboxSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupAdminLogicTransitionalOutboxSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupAdminLogicTransitionalOutboxSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupAdminLogicTransitionalOutboxSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupAdminLogicTransitionalOutboxSet represents a OutboxSet event raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalOutboxSet struct {
	Outbox common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterOutboxSet is a free log retrieval operation binding the contract event 0x0bff4fc5e4cd8fc762bca2b6ff29e3b73a463474097b3f1e972ed2a167b534a7.
//
// Solidity: event OutboxSet(address outbox)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) FilterOutboxSet(opts *bind.FilterOpts) (*RollupAdminLogicTransitionalOutboxSetIterator, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.FilterLogs(opts, "OutboxSet")
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitionalOutboxSetIterator{contract: _RollupAdminLogicTransitional.contract, event: "OutboxSet", logs: logs, sub: sub}, nil
}

// WatchOutboxSet is a free log subscription operation binding the contract event 0x0bff4fc5e4cd8fc762bca2b6ff29e3b73a463474097b3f1e972ed2a167b534a7.
//
// Solidity: event OutboxSet(address outbox)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) WatchOutboxSet(opts *bind.WatchOpts, sink chan<- *RollupAdminLogicTransitionalOutboxSet) (event.Subscription, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.WatchLogs(opts, "OutboxSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupAdminLogicTransitionalOutboxSet)
				if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "OutboxSet", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOutboxSet is a log parse operation binding the contract event 0x0bff4fc5e4cd8fc762bca2b6ff29e3b73a463474097b3f1e972ed2a167b534a7.
//
// Solidity: event OutboxSet(address outbox)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) ParseOutboxSet(log types.Log) (*RollupAdminLogicTransitionalOutboxSet, error) {
	event := new(RollupAdminLogicTransitionalOutboxSet)
	if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "OutboxSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupAdminLogicTransitionalPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalPausedIterator struct {
	Event *RollupAdminLogicTransitionalPaused // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupAdminLogicTransitionalPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupAdminLogicTransitionalPaused)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupAdminLogicTransitionalPaused)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupAdminLogicTransitionalPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupAdminLogicTransitionalPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupAdminLogicTransitionalPaused represents a Paused event raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) FilterPaused(opts *bind.FilterOpts) (*RollupAdminLogicTransitionalPausedIterator, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitionalPausedIterator{contract: _RollupAdminLogicTransitional.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *RollupAdminLogicTransitionalPaused) (event.Subscription, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupAdminLogicTransitionalPaused)
				if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "Paused", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParsePaused is a log parse operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) ParsePaused(log types.Log) (*RollupAdminLogicTransitionalPaused, error) {
	event := new(RollupAdminLogicTransitionalPaused)
	if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupAdminLogicTransitionalRollupChallengeStartedIterator is returned from FilterRollupChallengeStarted and is used to iterate over the raw logs and unpacked data for RollupChallengeStarted events raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalRollupChallengeStartedIterator struct {
	Event *RollupAdminLogicTransitionalRollupChallengeStarted // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupAdminLogicTransitionalRollupChallengeStartedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupAdminLogicTransitionalRollupChallengeStarted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupAdminLogicTransitionalRollupChallengeStarted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupAdminLogicTransitionalRollupChallengeStartedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupAdminLogicTransitionalRollupChallengeStartedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupAdminLogicTransitionalRollupChallengeStarted represents a RollupChallengeStarted event raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalRollupChallengeStarted struct {
	ChallengeIndex      uint64
	Asserter            common.Address
	Challenger          common.Address
	ChallengedAssertion uint64
	Raw                 types.Log // Blockchain specific contextual infos
}

// FilterRollupChallengeStarted is a free log retrieval operation binding the contract event 0x6db7dc2f507647d135035469b27aa79cea90582779d084a7821d6cd092cbd873.
//
// Solidity: event RollupChallengeStarted(uint64 indexed challengeIndex, address asserter, address challenger, uint64 challengedAssertion)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) FilterRollupChallengeStarted(opts *bind.FilterOpts, challengeIndex []uint64) (*RollupAdminLogicTransitionalRollupChallengeStartedIterator, error) {

	var challengeIndexRule []interface{}
	for _, challengeIndexItem := range challengeIndex {
		challengeIndexRule = append(challengeIndexRule, challengeIndexItem)
	}

	logs, sub, err := _RollupAdminLogicTransitional.contract.FilterLogs(opts, "RollupChallengeStarted", challengeIndexRule)
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitionalRollupChallengeStartedIterator{contract: _RollupAdminLogicTransitional.contract, event: "RollupChallengeStarted", logs: logs, sub: sub}, nil
}

// WatchRollupChallengeStarted is a free log subscription operation binding the contract event 0x6db7dc2f507647d135035469b27aa79cea90582779d084a7821d6cd092cbd873.
//
// Solidity: event RollupChallengeStarted(uint64 indexed challengeIndex, address asserter, address challenger, uint64 challengedAssertion)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) WatchRollupChallengeStarted(opts *bind.WatchOpts, sink chan<- *RollupAdminLogicTransitionalRollupChallengeStarted, challengeIndex []uint64) (event.Subscription, error) {

	var challengeIndexRule []interface{}
	for _, challengeIndexItem := range challengeIndex {
		challengeIndexRule = append(challengeIndexRule, challengeIndexItem)
	}

	logs, sub, err := _RollupAdminLogicTransitional.contract.WatchLogs(opts, "RollupChallengeStarted", challengeIndexRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupAdminLogicTransitionalRollupChallengeStarted)
				if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "RollupChallengeStarted", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRollupChallengeStarted is a log parse operation binding the contract event 0x6db7dc2f507647d135035469b27aa79cea90582779d084a7821d6cd092cbd873.
//
// Solidity: event RollupChallengeStarted(uint64 indexed challengeIndex, address asserter, address challenger, uint64 challengedAssertion)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) ParseRollupChallengeStarted(log types.Log) (*RollupAdminLogicTransitionalRollupChallengeStarted, error) {
	event := new(RollupAdminLogicTransitionalRollupChallengeStarted)
	if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "RollupChallengeStarted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupAdminLogicTransitionalRollupInitializedIterator is returned from FilterRollupInitialized and is used to iterate over the raw logs and unpacked data for RollupInitialized events raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalRollupInitializedIterator struct {
	Event *RollupAdminLogicTransitionalRollupInitialized // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupAdminLogicTransitionalRollupInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupAdminLogicTransitionalRollupInitialized)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupAdminLogicTransitionalRollupInitialized)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupAdminLogicTransitionalRollupInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupAdminLogicTransitionalRollupInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupAdminLogicTransitionalRollupInitialized represents a RollupInitialized event raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalRollupInitialized struct {
	MachineHash [32]byte
	ChainId     *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterRollupInitialized is a free log retrieval operation binding the contract event 0xfc1b83c11d99d08a938e0b82a0bd45f822f71ff5abf23f999c93c4533d752464.
//
// Solidity: event RollupInitialized(bytes32 machineHash, uint256 chainId)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) FilterRollupInitialized(opts *bind.FilterOpts) (*RollupAdminLogicTransitionalRollupInitializedIterator, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.FilterLogs(opts, "RollupInitialized")
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitionalRollupInitializedIterator{contract: _RollupAdminLogicTransitional.contract, event: "RollupInitialized", logs: logs, sub: sub}, nil
}

// WatchRollupInitialized is a free log subscription operation binding the contract event 0xfc1b83c11d99d08a938e0b82a0bd45f822f71ff5abf23f999c93c4533d752464.
//
// Solidity: event RollupInitialized(bytes32 machineHash, uint256 chainId)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) WatchRollupInitialized(opts *bind.WatchOpts, sink chan<- *RollupAdminLogicTransitionalRollupInitialized) (event.Subscription, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.WatchLogs(opts, "RollupInitialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupAdminLogicTransitionalRollupInitialized)
				if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "RollupInitialized", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRollupInitialized is a log parse operation binding the contract event 0xfc1b83c11d99d08a938e0b82a0bd45f822f71ff5abf23f999c93c4533d752464.
//
// Solidity: event RollupInitialized(bytes32 machineHash, uint256 chainId)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) ParseRollupInitialized(log types.Log) (*RollupAdminLogicTransitionalRollupInitialized, error) {
	event := new(RollupAdminLogicTransitionalRollupInitialized)
	if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "RollupInitialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupAdminLogicTransitionalSequencerInboxSetIterator is returned from FilterSequencerInboxSet and is used to iterate over the raw logs and unpacked data for SequencerInboxSet events raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalSequencerInboxSetIterator struct {
	Event *RollupAdminLogicTransitionalSequencerInboxSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupAdminLogicTransitionalSequencerInboxSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupAdminLogicTransitionalSequencerInboxSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupAdminLogicTransitionalSequencerInboxSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupAdminLogicTransitionalSequencerInboxSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupAdminLogicTransitionalSequencerInboxSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupAdminLogicTransitionalSequencerInboxSet represents a SequencerInboxSet event raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalSequencerInboxSet struct {
	NewSequencerInbox common.Address
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterSequencerInboxSet is a free log retrieval operation binding the contract event 0x82740fc8dc15b355f3eb60cd600d43cd104e6906458cccd4cb51bcd1384c0c34.
//
// Solidity: event SequencerInboxSet(address newSequencerInbox)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) FilterSequencerInboxSet(opts *bind.FilterOpts) (*RollupAdminLogicTransitionalSequencerInboxSetIterator, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.FilterLogs(opts, "SequencerInboxSet")
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitionalSequencerInboxSetIterator{contract: _RollupAdminLogicTransitional.contract, event: "SequencerInboxSet", logs: logs, sub: sub}, nil
}

// WatchSequencerInboxSet is a free log subscription operation binding the contract event 0x82740fc8dc15b355f3eb60cd600d43cd104e6906458cccd4cb51bcd1384c0c34.
//
// Solidity: event SequencerInboxSet(address newSequencerInbox)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) WatchSequencerInboxSet(opts *bind.WatchOpts, sink chan<- *RollupAdminLogicTransitionalSequencerInboxSet) (event.Subscription, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.WatchLogs(opts, "SequencerInboxSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupAdminLogicTransitionalSequencerInboxSet)
				if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "SequencerInboxSet", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseSequencerInboxSet is a log parse operation binding the contract event 0x82740fc8dc15b355f3eb60cd600d43cd104e6906458cccd4cb51bcd1384c0c34.
//
// Solidity: event SequencerInboxSet(address newSequencerInbox)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) ParseSequencerInboxSet(log types.Log) (*RollupAdminLogicTransitionalSequencerInboxSet, error) {
	event := new(RollupAdminLogicTransitionalSequencerInboxSet)
	if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "SequencerInboxSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupAdminLogicTransitionalStakersForceRefundedIterator is returned from FilterStakersForceRefunded and is used to iterate over the raw logs and unpacked data for StakersForceRefunded events raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalStakersForceRefundedIterator struct {
	Event *RollupAdminLogicTransitionalStakersForceRefunded // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupAdminLogicTransitionalStakersForceRefundedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupAdminLogicTransitionalStakersForceRefunded)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupAdminLogicTransitionalStakersForceRefunded)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupAdminLogicTransitionalStakersForceRefundedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupAdminLogicTransitionalStakersForceRefundedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupAdminLogicTransitionalStakersForceRefunded represents a StakersForceRefunded event raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalStakersForceRefunded struct {
	Staker []common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterStakersForceRefunded is a free log retrieval operation binding the contract event 0x53e7f63f13f0c1bf266cf49783f9c98757c2adbe729a1358bc92635b2b4d7352.
//
// Solidity: event StakersForceRefunded(address[] staker)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) FilterStakersForceRefunded(opts *bind.FilterOpts) (*RollupAdminLogicTransitionalStakersForceRefundedIterator, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.FilterLogs(opts, "StakersForceRefunded")
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitionalStakersForceRefundedIterator{contract: _RollupAdminLogicTransitional.contract, event: "StakersForceRefunded", logs: logs, sub: sub}, nil
}

// WatchStakersForceRefunded is a free log subscription operation binding the contract event 0x53e7f63f13f0c1bf266cf49783f9c98757c2adbe729a1358bc92635b2b4d7352.
//
// Solidity: event StakersForceRefunded(address[] staker)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) WatchStakersForceRefunded(opts *bind.WatchOpts, sink chan<- *RollupAdminLogicTransitionalStakersForceRefunded) (event.Subscription, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.WatchLogs(opts, "StakersForceRefunded")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupAdminLogicTransitionalStakersForceRefunded)
				if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "StakersForceRefunded", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseStakersForceRefunded is a log parse operation binding the contract event 0x53e7f63f13f0c1bf266cf49783f9c98757c2adbe729a1358bc92635b2b4d7352.
//
// Solidity: event StakersForceRefunded(address[] staker)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) ParseStakersForceRefunded(log types.Log) (*RollupAdminLogicTransitionalStakersForceRefunded, error) {
	event := new(RollupAdminLogicTransitionalStakersForceRefunded)
	if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "StakersForceRefunded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupAdminLogicTransitionalUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalUnpausedIterator struct {
	Event *RollupAdminLogicTransitionalUnpaused // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupAdminLogicTransitionalUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupAdminLogicTransitionalUnpaused)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupAdminLogicTransitionalUnpaused)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupAdminLogicTransitionalUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupAdminLogicTransitionalUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupAdminLogicTransitionalUnpaused represents a Unpaused event raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) FilterUnpaused(opts *bind.FilterOpts) (*RollupAdminLogicTransitionalUnpausedIterator, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitionalUnpausedIterator{contract: _RollupAdminLogicTransitional.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *RollupAdminLogicTransitionalUnpaused) (event.Subscription, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupAdminLogicTransitionalUnpaused)
				if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "Unpaused", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUnpaused is a log parse operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) ParseUnpaused(log types.Log) (*RollupAdminLogicTransitionalUnpaused, error) {
	event := new(RollupAdminLogicTransitionalUnpaused)
	if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupAdminLogicTransitionalUpgradedIterator is returned from FilterUpgraded and is used to iterate over the raw logs and unpacked data for Upgraded events raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalUpgradedIterator struct {
	Event *RollupAdminLogicTransitionalUpgraded // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupAdminLogicTransitionalUpgradedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupAdminLogicTransitionalUpgraded)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupAdminLogicTransitionalUpgraded)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupAdminLogicTransitionalUpgradedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupAdminLogicTransitionalUpgradedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupAdminLogicTransitionalUpgraded represents a Upgraded event raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalUpgraded struct {
	Implementation common.Address
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterUpgraded is a free log retrieval operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) FilterUpgraded(opts *bind.FilterOpts, implementation []common.Address) (*RollupAdminLogicTransitionalUpgradedIterator, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _RollupAdminLogicTransitional.contract.FilterLogs(opts, "Upgraded", implementationRule)
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitionalUpgradedIterator{contract: _RollupAdminLogicTransitional.contract, event: "Upgraded", logs: logs, sub: sub}, nil
}

// WatchUpgraded is a free log subscription operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) WatchUpgraded(opts *bind.WatchOpts, sink chan<- *RollupAdminLogicTransitionalUpgraded, implementation []common.Address) (event.Subscription, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _RollupAdminLogicTransitional.contract.WatchLogs(opts, "Upgraded", implementationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupAdminLogicTransitionalUpgraded)
				if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "Upgraded", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUpgraded is a log parse operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) ParseUpgraded(log types.Log) (*RollupAdminLogicTransitionalUpgraded, error) {
	event := new(RollupAdminLogicTransitionalUpgraded)
	if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "Upgraded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupAdminLogicTransitionalUpgradedSecondaryIterator is returned from FilterUpgradedSecondary and is used to iterate over the raw logs and unpacked data for UpgradedSecondary events raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalUpgradedSecondaryIterator struct {
	Event *RollupAdminLogicTransitionalUpgradedSecondary // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupAdminLogicTransitionalUpgradedSecondaryIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupAdminLogicTransitionalUpgradedSecondary)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupAdminLogicTransitionalUpgradedSecondary)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupAdminLogicTransitionalUpgradedSecondaryIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupAdminLogicTransitionalUpgradedSecondaryIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupAdminLogicTransitionalUpgradedSecondary represents a UpgradedSecondary event raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalUpgradedSecondary struct {
	Implementation common.Address
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterUpgradedSecondary is a free log retrieval operation binding the contract event 0xf7eed2a7fabbf1bec8d55ed5e785cc76622376dde5df4ff15470551e030b8134.
//
// Solidity: event UpgradedSecondary(address indexed implementation)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) FilterUpgradedSecondary(opts *bind.FilterOpts, implementation []common.Address) (*RollupAdminLogicTransitionalUpgradedSecondaryIterator, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _RollupAdminLogicTransitional.contract.FilterLogs(opts, "UpgradedSecondary", implementationRule)
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitionalUpgradedSecondaryIterator{contract: _RollupAdminLogicTransitional.contract, event: "UpgradedSecondary", logs: logs, sub: sub}, nil
}

// WatchUpgradedSecondary is a free log subscription operation binding the contract event 0xf7eed2a7fabbf1bec8d55ed5e785cc76622376dde5df4ff15470551e030b8134.
//
// Solidity: event UpgradedSecondary(address indexed implementation)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) WatchUpgradedSecondary(opts *bind.WatchOpts, sink chan<- *RollupAdminLogicTransitionalUpgradedSecondary, implementation []common.Address) (event.Subscription, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _RollupAdminLogicTransitional.contract.WatchLogs(opts, "UpgradedSecondary", implementationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupAdminLogicTransitionalUpgradedSecondary)
				if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "UpgradedSecondary", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUpgradedSecondary is a log parse operation binding the contract event 0xf7eed2a7fabbf1bec8d55ed5e785cc76622376dde5df4ff15470551e030b8134.
//
// Solidity: event UpgradedSecondary(address indexed implementation)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) ParseUpgradedSecondary(log types.Log) (*RollupAdminLogicTransitionalUpgradedSecondary, error) {
	event := new(RollupAdminLogicTransitionalUpgradedSecondary)
	if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "UpgradedSecondary", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupAdminLogicTransitionalUserStakeUpdatedIterator is returned from FilterUserStakeUpdated and is used to iterate over the raw logs and unpacked data for UserStakeUpdated events raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalUserStakeUpdatedIterator struct {
	Event *RollupAdminLogicTransitionalUserStakeUpdated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupAdminLogicTransitionalUserStakeUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupAdminLogicTransitionalUserStakeUpdated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupAdminLogicTransitionalUserStakeUpdated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupAdminLogicTransitionalUserStakeUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupAdminLogicTransitionalUserStakeUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupAdminLogicTransitionalUserStakeUpdated represents a UserStakeUpdated event raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalUserStakeUpdated struct {
	User              common.Address
	WithdrawalAddress common.Address
	InitialBalance    *big.Int
	FinalBalance      *big.Int
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterUserStakeUpdated is a free log retrieval operation binding the contract event 0xd957cf2340073335d256f72a9ef89cf1a43c31143341a6a53575ef33e987beb8.
//
// Solidity: event UserStakeUpdated(address indexed user, address indexed withdrawalAddress, uint256 initialBalance, uint256 finalBalance)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) FilterUserStakeUpdated(opts *bind.FilterOpts, user []common.Address, withdrawalAddress []common.Address) (*RollupAdminLogicTransitionalUserStakeUpdatedIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}
	var withdrawalAddressRule []interface{}
	for _, withdrawalAddressItem := range withdrawalAddress {
		withdrawalAddressRule = append(withdrawalAddressRule, withdrawalAddressItem)
	}

	logs, sub, err := _RollupAdminLogicTransitional.contract.FilterLogs(opts, "UserStakeUpdated", userRule, withdrawalAddressRule)
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitionalUserStakeUpdatedIterator{contract: _RollupAdminLogicTransitional.contract, event: "UserStakeUpdated", logs: logs, sub: sub}, nil
}

// WatchUserStakeUpdated is a free log subscription operation binding the contract event 0xd957cf2340073335d256f72a9ef89cf1a43c31143341a6a53575ef33e987beb8.
//
// Solidity: event UserStakeUpdated(address indexed user, address indexed withdrawalAddress, uint256 initialBalance, uint256 finalBalance)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) WatchUserStakeUpdated(opts *bind.WatchOpts, sink chan<- *RollupAdminLogicTransitionalUserStakeUpdated, user []common.Address, withdrawalAddress []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}
	var withdrawalAddressRule []interface{}
	for _, withdrawalAddressItem := range withdrawalAddress {
		withdrawalAddressRule = append(withdrawalAddressRule, withdrawalAddressItem)
	}

	logs, sub, err := _RollupAdminLogicTransitional.contract.WatchLogs(opts, "UserStakeUpdated", userRule, withdrawalAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupAdminLogicTransitionalUserStakeUpdated)
				if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "UserStakeUpdated", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUserStakeUpdated is a log parse operation binding the contract event 0xd957cf2340073335d256f72a9ef89cf1a43c31143341a6a53575ef33e987beb8.
//
// Solidity: event UserStakeUpdated(address indexed user, address indexed withdrawalAddress, uint256 initialBalance, uint256 finalBalance)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) ParseUserStakeUpdated(log types.Log) (*RollupAdminLogicTransitionalUserStakeUpdated, error) {
	event := new(RollupAdminLogicTransitionalUserStakeUpdated)
	if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "UserStakeUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupAdminLogicTransitionalUserWithdrawableFundsUpdatedIterator is returned from FilterUserWithdrawableFundsUpdated and is used to iterate over the raw logs and unpacked data for UserWithdrawableFundsUpdated events raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalUserWithdrawableFundsUpdatedIterator struct {
	Event *RollupAdminLogicTransitionalUserWithdrawableFundsUpdated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupAdminLogicTransitionalUserWithdrawableFundsUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupAdminLogicTransitionalUserWithdrawableFundsUpdated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupAdminLogicTransitionalUserWithdrawableFundsUpdated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupAdminLogicTransitionalUserWithdrawableFundsUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupAdminLogicTransitionalUserWithdrawableFundsUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupAdminLogicTransitionalUserWithdrawableFundsUpdated represents a UserWithdrawableFundsUpdated event raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalUserWithdrawableFundsUpdated struct {
	User           common.Address
	InitialBalance *big.Int
	FinalBalance   *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterUserWithdrawableFundsUpdated is a free log retrieval operation binding the contract event 0xa740af14c56e4e04a617b1de1eb20de73270decbaaead14f142aabf3038e5ae2.
//
// Solidity: event UserWithdrawableFundsUpdated(address indexed user, uint256 initialBalance, uint256 finalBalance)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) FilterUserWithdrawableFundsUpdated(opts *bind.FilterOpts, user []common.Address) (*RollupAdminLogicTransitionalUserWithdrawableFundsUpdatedIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _RollupAdminLogicTransitional.contract.FilterLogs(opts, "UserWithdrawableFundsUpdated", userRule)
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitionalUserWithdrawableFundsUpdatedIterator{contract: _RollupAdminLogicTransitional.contract, event: "UserWithdrawableFundsUpdated", logs: logs, sub: sub}, nil
}

// WatchUserWithdrawableFundsUpdated is a free log subscription operation binding the contract event 0xa740af14c56e4e04a617b1de1eb20de73270decbaaead14f142aabf3038e5ae2.
//
// Solidity: event UserWithdrawableFundsUpdated(address indexed user, uint256 initialBalance, uint256 finalBalance)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) WatchUserWithdrawableFundsUpdated(opts *bind.WatchOpts, sink chan<- *RollupAdminLogicTransitionalUserWithdrawableFundsUpdated, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _RollupAdminLogicTransitional.contract.WatchLogs(opts, "UserWithdrawableFundsUpdated", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupAdminLogicTransitionalUserWithdrawableFundsUpdated)
				if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "UserWithdrawableFundsUpdated", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUserWithdrawableFundsUpdated is a log parse operation binding the contract event 0xa740af14c56e4e04a617b1de1eb20de73270decbaaead14f142aabf3038e5ae2.
//
// Solidity: event UserWithdrawableFundsUpdated(address indexed user, uint256 initialBalance, uint256 finalBalance)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) ParseUserWithdrawableFundsUpdated(log types.Log) (*RollupAdminLogicTransitionalUserWithdrawableFundsUpdated, error) {
	event := new(RollupAdminLogicTransitionalUserWithdrawableFundsUpdated)
	if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "UserWithdrawableFundsUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupAdminLogicTransitionalValidatorAfkBlocksSetIterator is returned from FilterValidatorAfkBlocksSet and is used to iterate over the raw logs and unpacked data for ValidatorAfkBlocksSet events raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalValidatorAfkBlocksSetIterator struct {
	Event *RollupAdminLogicTransitionalValidatorAfkBlocksSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupAdminLogicTransitionalValidatorAfkBlocksSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupAdminLogicTransitionalValidatorAfkBlocksSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupAdminLogicTransitionalValidatorAfkBlocksSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupAdminLogicTransitionalValidatorAfkBlocksSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupAdminLogicTransitionalValidatorAfkBlocksSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupAdminLogicTransitionalValidatorAfkBlocksSet represents a ValidatorAfkBlocksSet event raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalValidatorAfkBlocksSet struct {
	NewPeriod *big.Int
	Raw       types.Log // Blockchain specific contextual infos
}

// FilterValidatorAfkBlocksSet is a free log retrieval operation binding the contract event 0x43f7dc42145cd896e425c1ba47e44ad7fac3214c8993455b88ea382f68a5ed33.
//
// Solidity: event ValidatorAfkBlocksSet(uint256 newPeriod)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) FilterValidatorAfkBlocksSet(opts *bind.FilterOpts) (*RollupAdminLogicTransitionalValidatorAfkBlocksSetIterator, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.FilterLogs(opts, "ValidatorAfkBlocksSet")
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitionalValidatorAfkBlocksSetIterator{contract: _RollupAdminLogicTransitional.contract, event: "ValidatorAfkBlocksSet", logs: logs, sub: sub}, nil
}

// WatchValidatorAfkBlocksSet is a free log subscription operation binding the contract event 0x43f7dc42145cd896e425c1ba47e44ad7fac3214c8993455b88ea382f68a5ed33.
//
// Solidity: event ValidatorAfkBlocksSet(uint256 newPeriod)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) WatchValidatorAfkBlocksSet(opts *bind.WatchOpts, sink chan<- *RollupAdminLogicTransitionalValidatorAfkBlocksSet) (event.Subscription, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.WatchLogs(opts, "ValidatorAfkBlocksSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupAdminLogicTransitionalValidatorAfkBlocksSet)
				if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "ValidatorAfkBlocksSet", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseValidatorAfkBlocksSet is a log parse operation binding the contract event 0x43f7dc42145cd896e425c1ba47e44ad7fac3214c8993455b88ea382f68a5ed33.
//
// Solidity: event ValidatorAfkBlocksSet(uint256 newPeriod)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) ParseValidatorAfkBlocksSet(log types.Log) (*RollupAdminLogicTransitionalValidatorAfkBlocksSet, error) {
	event := new(RollupAdminLogicTransitionalValidatorAfkBlocksSet)
	if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "ValidatorAfkBlocksSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupAdminLogicTransitionalValidatorWhitelistDisabledSetIterator is returned from FilterValidatorWhitelistDisabledSet and is used to iterate over the raw logs and unpacked data for ValidatorWhitelistDisabledSet events raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalValidatorWhitelistDisabledSetIterator struct {
	Event *RollupAdminLogicTransitionalValidatorWhitelistDisabledSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupAdminLogicTransitionalValidatorWhitelistDisabledSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupAdminLogicTransitionalValidatorWhitelistDisabledSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupAdminLogicTransitionalValidatorWhitelistDisabledSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupAdminLogicTransitionalValidatorWhitelistDisabledSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupAdminLogicTransitionalValidatorWhitelistDisabledSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupAdminLogicTransitionalValidatorWhitelistDisabledSet represents a ValidatorWhitelistDisabledSet event raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalValidatorWhitelistDisabledSet struct {
	ValidatorWhitelistDisabled bool
	Raw                        types.Log // Blockchain specific contextual infos
}

// FilterValidatorWhitelistDisabledSet is a free log retrieval operation binding the contract event 0x016436ae56a1958a8efa3965e4839a8a90009e0a225fd19fe89b701c99f3e6e9.
//
// Solidity: event ValidatorWhitelistDisabledSet(bool _validatorWhitelistDisabled)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) FilterValidatorWhitelistDisabledSet(opts *bind.FilterOpts) (*RollupAdminLogicTransitionalValidatorWhitelistDisabledSetIterator, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.FilterLogs(opts, "ValidatorWhitelistDisabledSet")
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitionalValidatorWhitelistDisabledSetIterator{contract: _RollupAdminLogicTransitional.contract, event: "ValidatorWhitelistDisabledSet", logs: logs, sub: sub}, nil
}

// WatchValidatorWhitelistDisabledSet is a free log subscription operation binding the contract event 0x016436ae56a1958a8efa3965e4839a8a90009e0a225fd19fe89b701c99f3e6e9.
//
// Solidity: event ValidatorWhitelistDisabledSet(bool _validatorWhitelistDisabled)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) WatchValidatorWhitelistDisabledSet(opts *bind.WatchOpts, sink chan<- *RollupAdminLogicTransitionalValidatorWhitelistDisabledSet) (event.Subscription, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.WatchLogs(opts, "ValidatorWhitelistDisabledSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupAdminLogicTransitionalValidatorWhitelistDisabledSet)
				if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "ValidatorWhitelistDisabledSet", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseValidatorWhitelistDisabledSet is a log parse operation binding the contract event 0x016436ae56a1958a8efa3965e4839a8a90009e0a225fd19fe89b701c99f3e6e9.
//
// Solidity: event ValidatorWhitelistDisabledSet(bool _validatorWhitelistDisabled)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) ParseValidatorWhitelistDisabledSet(log types.Log) (*RollupAdminLogicTransitionalValidatorWhitelistDisabledSet, error) {
	event := new(RollupAdminLogicTransitionalValidatorWhitelistDisabledSet)
	if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "ValidatorWhitelistDisabledSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupAdminLogicTransitionalValidatorsSetIterator is returned from FilterValidatorsSet and is used to iterate over the raw logs and unpacked data for ValidatorsSet events raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalValidatorsSetIterator struct {
	Event *RollupAdminLogicTransitionalValidatorsSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupAdminLogicTransitionalValidatorsSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupAdminLogicTransitionalValidatorsSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupAdminLogicTransitionalValidatorsSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupAdminLogicTransitionalValidatorsSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupAdminLogicTransitionalValidatorsSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupAdminLogicTransitionalValidatorsSet represents a ValidatorsSet event raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalValidatorsSet struct {
	Validators []common.Address
	Enabled    []bool
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterValidatorsSet is a free log retrieval operation binding the contract event 0x0d9690f97165f35991ae60d2a97e04aff472c08729722a9236ff1bc8b9ba90c0.
//
// Solidity: event ValidatorsSet(address[] validators, bool[] enabled)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) FilterValidatorsSet(opts *bind.FilterOpts) (*RollupAdminLogicTransitionalValidatorsSetIterator, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.FilterLogs(opts, "ValidatorsSet")
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitionalValidatorsSetIterator{contract: _RollupAdminLogicTransitional.contract, event: "ValidatorsSet", logs: logs, sub: sub}, nil
}

// WatchValidatorsSet is a free log subscription operation binding the contract event 0x0d9690f97165f35991ae60d2a97e04aff472c08729722a9236ff1bc8b9ba90c0.
//
// Solidity: event ValidatorsSet(address[] validators, bool[] enabled)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) WatchValidatorsSet(opts *bind.WatchOpts, sink chan<- *RollupAdminLogicTransitionalValidatorsSet) (event.Subscription, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.WatchLogs(opts, "ValidatorsSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupAdminLogicTransitionalValidatorsSet)
				if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "ValidatorsSet", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseValidatorsSet is a log parse operation binding the contract event 0x0d9690f97165f35991ae60d2a97e04aff472c08729722a9236ff1bc8b9ba90c0.
//
// Solidity: event ValidatorsSet(address[] validators, bool[] enabled)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) ParseValidatorsSet(log types.Log) (*RollupAdminLogicTransitionalValidatorsSet, error) {
	event := new(RollupAdminLogicTransitionalValidatorsSet)
	if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "ValidatorsSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupAdminLogicTransitionalWasmModuleRootSetIterator is returned from FilterWasmModuleRootSet and is used to iterate over the raw logs and unpacked data for WasmModuleRootSet events raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalWasmModuleRootSetIterator struct {
	Event *RollupAdminLogicTransitionalWasmModuleRootSet // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupAdminLogicTransitionalWasmModuleRootSetIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupAdminLogicTransitionalWasmModuleRootSet)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupAdminLogicTransitionalWasmModuleRootSet)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupAdminLogicTransitionalWasmModuleRootSetIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupAdminLogicTransitionalWasmModuleRootSetIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupAdminLogicTransitionalWasmModuleRootSet represents a WasmModuleRootSet event raised by the RollupAdminLogicTransitional contract.
type RollupAdminLogicTransitionalWasmModuleRootSet struct {
	NewWasmModuleRoot [32]byte
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterWasmModuleRootSet is a free log retrieval operation binding the contract event 0x7c4db9e8738aa15b72d17ae77a824047a59f8657e14b5a5a75cb6d08213a1db7.
//
// Solidity: event WasmModuleRootSet(bytes32 newWasmModuleRoot)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) FilterWasmModuleRootSet(opts *bind.FilterOpts) (*RollupAdminLogicTransitionalWasmModuleRootSetIterator, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.FilterLogs(opts, "WasmModuleRootSet")
	if err != nil {
		return nil, err
	}
	return &RollupAdminLogicTransitionalWasmModuleRootSetIterator{contract: _RollupAdminLogicTransitional.contract, event: "WasmModuleRootSet", logs: logs, sub: sub}, nil
}

// WatchWasmModuleRootSet is a free log subscription operation binding the contract event 0x7c4db9e8738aa15b72d17ae77a824047a59f8657e14b5a5a75cb6d08213a1db7.
//
// Solidity: event WasmModuleRootSet(bytes32 newWasmModuleRoot)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) WatchWasmModuleRootSet(opts *bind.WatchOpts, sink chan<- *RollupAdminLogicTransitionalWasmModuleRootSet) (event.Subscription, error) {

	logs, sub, err := _RollupAdminLogicTransitional.contract.WatchLogs(opts, "WasmModuleRootSet")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupAdminLogicTransitionalWasmModuleRootSet)
				if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "WasmModuleRootSet", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseWasmModuleRootSet is a log parse operation binding the contract event 0x7c4db9e8738aa15b72d17ae77a824047a59f8657e14b5a5a75cb6d08213a1db7.
//
// Solidity: event WasmModuleRootSet(bytes32 newWasmModuleRoot)
func (_RollupAdminLogicTransitional *RollupAdminLogicTransitionalFilterer) ParseWasmModuleRootSet(log types.Log) (*RollupAdminLogicTransitionalWasmModuleRootSet, error) {
	event := new(RollupAdminLogicTransitionalWasmModuleRootSet)
	if err := _RollupAdminLogicTransitional.contract.UnpackLog(event, "WasmModuleRootSet", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupCoreTransitionMetaData contains all meta data concerning the RollupCoreTransition contract.
var RollupCoreTransitionMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"blockHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"sendRoot\",\"type\":\"bytes32\"}],\"name\":\"AssertionConfirmed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"parentAssertionHash\",\"type\":\"bytes32\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"prevPrevAssertionHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"sequencerBatchAcc\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"nextInboxPosition\",\"type\":\"uint64\"}],\"internalType\":\"structLegacyConfigData\",\"name\":\"configData\",\"type\":\"tuple\"}],\"internalType\":\"structLegacyBeforeStateData\",\"name\":\"beforeStateData\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"beforeState\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"afterState\",\"type\":\"tuple\"}],\"indexed\":false,\"internalType\":\"structLegacyAssertionInputs\",\"name\":\"assertion\",\"type\":\"tuple\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"afterInboxBatchAcc\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"targetParentChainBlockHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"}],\"name\":\"AssertionCreated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"parentAssertionHash\",\"type\":\"bytes32\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"prevPrevAssertionHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"sequencerBatchAcc\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"bytes32\",\"name\":\"targetParentChainBlockHash\",\"type\":\"bytes32\"}],\"internalType\":\"structConfigData\",\"name\":\"configData\",\"type\":\"tuple\"}],\"internalType\":\"structBeforeStateData\",\"name\":\"beforeStateData\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"beforeState\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"afterState\",\"type\":\"tuple\"}],\"indexed\":false,\"internalType\":\"structAssertionInputs\",\"name\":\"assertion\",\"type\":\"tuple\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"afterInboxBatchAcc\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"targetParentChainBlockHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"}],\"name\":\"AssertionCreated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"version\",\"type\":\"uint8\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"challengeIndex\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"asserter\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"challenger\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"challengedAssertion\",\"type\":\"uint64\"}],\"name\":\"RollupChallengeStarted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"machineHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"chainId\",\"type\":\"uint256\"}],\"name\":\"RollupInitialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"withdrawalAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"initialBalance\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"finalBalance\",\"type\":\"uint256\"}],\"name\":\"UserStakeUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"initialBalance\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"finalBalance\",\"type\":\"uint256\"}],\"name\":\"UserWithdrawableFundsUpdated\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"_stakerMap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountStaked\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"latestStakedAssertion\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"index\",\"type\":\"uint64\"},{\"internalType\":\"bool\",\"name\":\"isStaked\",\"type\":\"bool\"},{\"internalType\":\"address\",\"name\":\"withdrawalAddress\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"staker\",\"type\":\"address\"}],\"name\":\"amountStaked\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"anyTrustFastConfirmer\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"baseStake\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"bridge\",\"outputs\":[{\"internalType\":\"contractIBridge\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"chainId\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"challengeGracePeriodBlocks\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"challengeManager\",\"outputs\":[{\"internalType\":\"contractIEdgeChallengeManager\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"confirmPeriodBlocks\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"genesisAssertionHash\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"}],\"name\":\"getAssertion\",\"outputs\":[{\"components\":[{\"internalType\":\"uint64\",\"name\":\"firstChildBlock\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"secondChildBlock\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"createdAtBlock\",\"type\":\"uint64\"},{\"internalType\":\"bool\",\"name\":\"isFirstChild\",\"type\":\"bool\"},{\"internalType\":\"enumAssertionStatus\",\"name\":\"status\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"configHash\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionNode\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"}],\"name\":\"getAssertionCreationBlockForLogLookup\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"}],\"name\":\"getFirstChildCreationBlock\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"}],\"name\":\"getSecondChildCreationBlock\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"staker\",\"type\":\"address\"}],\"name\":\"getStaker\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"amountStaked\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"latestStakedAssertion\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"index\",\"type\":\"uint64\"},{\"internalType\":\"bool\",\"name\":\"isStaked\",\"type\":\"bool\"},{\"internalType\":\"address\",\"name\":\"withdrawalAddress\",\"type\":\"address\"}],\"internalType\":\"structIRollupCore.Staker\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"stakerNum\",\"type\":\"uint64\"}],\"name\":\"getStakerAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getValidators\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"inbox\",\"outputs\":[{\"internalType\":\"contractIInboxBase\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"}],\"name\":\"isFirstChild\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"}],\"name\":\"isPending\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"staker\",\"type\":\"address\"}],\"name\":\"isStaked\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"validator\",\"type\":\"address\"}],\"name\":\"isValidator\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"latestConfirmed\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"staker\",\"type\":\"address\"}],\"name\":\"latestStakedAssertion\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"loserStakeEscrow\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"melConfig\",\"outputs\":[{\"internalType\":\"contractIMelConfig\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"minimumAssertionPeriod\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"outbox\",\"outputs\":[{\"internalType\":\"contractIOutbox\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rollupDeploymentBlock\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rollupEventInbox\",\"outputs\":[{\"internalType\":\"contractIRollupEventInbox\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"sequencerInbox\",\"outputs\":[{\"internalType\":\"contractISequencerInbox\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"stakeToken\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"stakerCount\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalWithdrawableFunds\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"state\",\"type\":\"tuple\"},{\"internalType\":\"bytes32\",\"name\":\"prevAssertionHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"inboxAcc\",\"type\":\"bytes32\"}],\"name\":\"validateAssertionHash\",\"outputs\":[],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"nextInboxPosition\",\"type\":\"uint64\"}],\"internalType\":\"structLegacyConfigData\",\"name\":\"configData\",\"type\":\"tuple\"}],\"name\":\"validateConfig\",\"outputs\":[],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"bytes32\",\"name\":\"targetParentChainBlockHash\",\"type\":\"bytes32\"}],\"internalType\":\"structConfigData\",\"name\":\"configData\",\"type\":\"tuple\"}],\"name\":\"validateConfig\",\"outputs\":[],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"validatorAfkBlocks\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"validatorWalletCreator\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"validatorWhitelistDisabled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"wasmModuleRoot\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"}],\"name\":\"withdrawableFunds\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"staker\",\"type\":\"address\"}],\"name\":\"withdrawalAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// RollupCoreTransitionABI is the input ABI used to generate the binding from.
// Deprecated: Use RollupCoreTransitionMetaData.ABI instead.
var RollupCoreTransitionABI = RollupCoreTransitionMetaData.ABI

// RollupCoreTransition is an auto generated Go binding around an Ethereum contract.
type RollupCoreTransition struct {
	RollupCoreTransitionCaller     // Read-only binding to the contract
	RollupCoreTransitionTransactor // Write-only binding to the contract
	RollupCoreTransitionFilterer   // Log filterer for contract events
}

// RollupCoreTransitionCaller is an auto generated read-only Go binding around an Ethereum contract.
type RollupCoreTransitionCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RollupCoreTransitionTransactor is an auto generated write-only Go binding around an Ethereum contract.
type RollupCoreTransitionTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RollupCoreTransitionFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type RollupCoreTransitionFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RollupCoreTransitionSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type RollupCoreTransitionSession struct {
	Contract     *RollupCoreTransition // Generic contract binding to set the session for
	CallOpts     bind.CallOpts         // Call options to use throughout this session
	TransactOpts bind.TransactOpts     // Transaction auth options to use throughout this session
}

// RollupCoreTransitionCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type RollupCoreTransitionCallerSession struct {
	Contract *RollupCoreTransitionCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts               // Call options to use throughout this session
}

// RollupCoreTransitionTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type RollupCoreTransitionTransactorSession struct {
	Contract     *RollupCoreTransitionTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts               // Transaction auth options to use throughout this session
}

// RollupCoreTransitionRaw is an auto generated low-level Go binding around an Ethereum contract.
type RollupCoreTransitionRaw struct {
	Contract *RollupCoreTransition // Generic contract binding to access the raw methods on
}

// RollupCoreTransitionCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type RollupCoreTransitionCallerRaw struct {
	Contract *RollupCoreTransitionCaller // Generic read-only contract binding to access the raw methods on
}

// RollupCoreTransitionTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type RollupCoreTransitionTransactorRaw struct {
	Contract *RollupCoreTransitionTransactor // Generic write-only contract binding to access the raw methods on
}

// NewRollupCoreTransition creates a new instance of RollupCoreTransition, bound to a specific deployed contract.
func NewRollupCoreTransition(address common.Address, backend bind.ContractBackend) (*RollupCoreTransition, error) {
	contract, err := bindRollupCoreTransition(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &RollupCoreTransition{RollupCoreTransitionCaller: RollupCoreTransitionCaller{contract: contract}, RollupCoreTransitionTransactor: RollupCoreTransitionTransactor{contract: contract}, RollupCoreTransitionFilterer: RollupCoreTransitionFilterer{contract: contract}}, nil
}

// NewRollupCoreTransitionCaller creates a new read-only instance of RollupCoreTransition, bound to a specific deployed contract.
func NewRollupCoreTransitionCaller(address common.Address, caller bind.ContractCaller) (*RollupCoreTransitionCaller, error) {
	contract, err := bindRollupCoreTransition(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &RollupCoreTransitionCaller{contract: contract}, nil
}

// NewRollupCoreTransitionTransactor creates a new write-only instance of RollupCoreTransition, bound to a specific deployed contract.
func NewRollupCoreTransitionTransactor(address common.Address, transactor bind.ContractTransactor) (*RollupCoreTransitionTransactor, error) {
	contract, err := bindRollupCoreTransition(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &RollupCoreTransitionTransactor{contract: contract}, nil
}

// NewRollupCoreTransitionFilterer creates a new log filterer instance of RollupCoreTransition, bound to a specific deployed contract.
func NewRollupCoreTransitionFilterer(address common.Address, filterer bind.ContractFilterer) (*RollupCoreTransitionFilterer, error) {
	contract, err := bindRollupCoreTransition(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &RollupCoreTransitionFilterer{contract: contract}, nil
}

// bindRollupCoreTransition binds a generic wrapper to an already deployed contract.
func bindRollupCoreTransition(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := RollupCoreTransitionMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_RollupCoreTransition *RollupCoreTransitionRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _RollupCoreTransition.Contract.RollupCoreTransitionCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_RollupCoreTransition *RollupCoreTransitionRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RollupCoreTransition.Contract.RollupCoreTransitionTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_RollupCoreTransition *RollupCoreTransitionRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _RollupCoreTransition.Contract.RollupCoreTransitionTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_RollupCoreTransition *RollupCoreTransitionCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _RollupCoreTransition.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_RollupCoreTransition *RollupCoreTransitionTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RollupCoreTransition.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_RollupCoreTransition *RollupCoreTransitionTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _RollupCoreTransition.Contract.contract.Transact(opts, method, params...)
}

// StakerMap is a free data retrieval call binding the contract method 0xe8bd4922.
//
// Solidity: function _stakerMap(address ) view returns(uint256 amountStaked, bytes32 latestStakedAssertion, uint64 index, bool isStaked, address withdrawalAddress)
func (_RollupCoreTransition *RollupCoreTransitionCaller) StakerMap(opts *bind.CallOpts, arg0 common.Address) (struct {
	AmountStaked          *big.Int
	LatestStakedAssertion [32]byte
	Index                 uint64
	IsStaked              bool
	WithdrawalAddress     common.Address
}, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "_stakerMap", arg0)

	outstruct := new(struct {
		AmountStaked          *big.Int
		LatestStakedAssertion [32]byte
		Index                 uint64
		IsStaked              bool
		WithdrawalAddress     common.Address
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.AmountStaked = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.LatestStakedAssertion = *abi.ConvertType(out[1], new([32]byte)).(*[32]byte)
	outstruct.Index = *abi.ConvertType(out[2], new(uint64)).(*uint64)
	outstruct.IsStaked = *abi.ConvertType(out[3], new(bool)).(*bool)
	outstruct.WithdrawalAddress = *abi.ConvertType(out[4], new(common.Address)).(*common.Address)

	return *outstruct, err

}

// StakerMap is a free data retrieval call binding the contract method 0xe8bd4922.
//
// Solidity: function _stakerMap(address ) view returns(uint256 amountStaked, bytes32 latestStakedAssertion, uint64 index, bool isStaked, address withdrawalAddress)
func (_RollupCoreTransition *RollupCoreTransitionSession) StakerMap(arg0 common.Address) (struct {
	AmountStaked          *big.Int
	LatestStakedAssertion [32]byte
	Index                 uint64
	IsStaked              bool
	WithdrawalAddress     common.Address
}, error) {
	return _RollupCoreTransition.Contract.StakerMap(&_RollupCoreTransition.CallOpts, arg0)
}

// StakerMap is a free data retrieval call binding the contract method 0xe8bd4922.
//
// Solidity: function _stakerMap(address ) view returns(uint256 amountStaked, bytes32 latestStakedAssertion, uint64 index, bool isStaked, address withdrawalAddress)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) StakerMap(arg0 common.Address) (struct {
	AmountStaked          *big.Int
	LatestStakedAssertion [32]byte
	Index                 uint64
	IsStaked              bool
	WithdrawalAddress     common.Address
}, error) {
	return _RollupCoreTransition.Contract.StakerMap(&_RollupCoreTransition.CallOpts, arg0)
}

// AmountStaked is a free data retrieval call binding the contract method 0xef40a670.
//
// Solidity: function amountStaked(address staker) view returns(uint256)
func (_RollupCoreTransition *RollupCoreTransitionCaller) AmountStaked(opts *bind.CallOpts, staker common.Address) (*big.Int, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "amountStaked", staker)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AmountStaked is a free data retrieval call binding the contract method 0xef40a670.
//
// Solidity: function amountStaked(address staker) view returns(uint256)
func (_RollupCoreTransition *RollupCoreTransitionSession) AmountStaked(staker common.Address) (*big.Int, error) {
	return _RollupCoreTransition.Contract.AmountStaked(&_RollupCoreTransition.CallOpts, staker)
}

// AmountStaked is a free data retrieval call binding the contract method 0xef40a670.
//
// Solidity: function amountStaked(address staker) view returns(uint256)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) AmountStaked(staker common.Address) (*big.Int, error) {
	return _RollupCoreTransition.Contract.AmountStaked(&_RollupCoreTransition.CallOpts, staker)
}

// AnyTrustFastConfirmer is a free data retrieval call binding the contract method 0x55840a58.
//
// Solidity: function anyTrustFastConfirmer() view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionCaller) AnyTrustFastConfirmer(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "anyTrustFastConfirmer")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AnyTrustFastConfirmer is a free data retrieval call binding the contract method 0x55840a58.
//
// Solidity: function anyTrustFastConfirmer() view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionSession) AnyTrustFastConfirmer() (common.Address, error) {
	return _RollupCoreTransition.Contract.AnyTrustFastConfirmer(&_RollupCoreTransition.CallOpts)
}

// AnyTrustFastConfirmer is a free data retrieval call binding the contract method 0x55840a58.
//
// Solidity: function anyTrustFastConfirmer() view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) AnyTrustFastConfirmer() (common.Address, error) {
	return _RollupCoreTransition.Contract.AnyTrustFastConfirmer(&_RollupCoreTransition.CallOpts)
}

// BaseStake is a free data retrieval call binding the contract method 0x76e7e23b.
//
// Solidity: function baseStake() view returns(uint256)
func (_RollupCoreTransition *RollupCoreTransitionCaller) BaseStake(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "baseStake")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BaseStake is a free data retrieval call binding the contract method 0x76e7e23b.
//
// Solidity: function baseStake() view returns(uint256)
func (_RollupCoreTransition *RollupCoreTransitionSession) BaseStake() (*big.Int, error) {
	return _RollupCoreTransition.Contract.BaseStake(&_RollupCoreTransition.CallOpts)
}

// BaseStake is a free data retrieval call binding the contract method 0x76e7e23b.
//
// Solidity: function baseStake() view returns(uint256)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) BaseStake() (*big.Int, error) {
	return _RollupCoreTransition.Contract.BaseStake(&_RollupCoreTransition.CallOpts)
}

// Bridge is a free data retrieval call binding the contract method 0xe78cea92.
//
// Solidity: function bridge() view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionCaller) Bridge(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "bridge")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Bridge is a free data retrieval call binding the contract method 0xe78cea92.
//
// Solidity: function bridge() view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionSession) Bridge() (common.Address, error) {
	return _RollupCoreTransition.Contract.Bridge(&_RollupCoreTransition.CallOpts)
}

// Bridge is a free data retrieval call binding the contract method 0xe78cea92.
//
// Solidity: function bridge() view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) Bridge() (common.Address, error) {
	return _RollupCoreTransition.Contract.Bridge(&_RollupCoreTransition.CallOpts)
}

// ChainId is a free data retrieval call binding the contract method 0x9a8a0592.
//
// Solidity: function chainId() view returns(uint256)
func (_RollupCoreTransition *RollupCoreTransitionCaller) ChainId(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "chainId")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ChainId is a free data retrieval call binding the contract method 0x9a8a0592.
//
// Solidity: function chainId() view returns(uint256)
func (_RollupCoreTransition *RollupCoreTransitionSession) ChainId() (*big.Int, error) {
	return _RollupCoreTransition.Contract.ChainId(&_RollupCoreTransition.CallOpts)
}

// ChainId is a free data retrieval call binding the contract method 0x9a8a0592.
//
// Solidity: function chainId() view returns(uint256)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) ChainId() (*big.Int, error) {
	return _RollupCoreTransition.Contract.ChainId(&_RollupCoreTransition.CallOpts)
}

// ChallengeGracePeriodBlocks is a free data retrieval call binding the contract method 0x3be680ea.
//
// Solidity: function challengeGracePeriodBlocks() view returns(uint64)
func (_RollupCoreTransition *RollupCoreTransitionCaller) ChallengeGracePeriodBlocks(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "challengeGracePeriodBlocks")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// ChallengeGracePeriodBlocks is a free data retrieval call binding the contract method 0x3be680ea.
//
// Solidity: function challengeGracePeriodBlocks() view returns(uint64)
func (_RollupCoreTransition *RollupCoreTransitionSession) ChallengeGracePeriodBlocks() (uint64, error) {
	return _RollupCoreTransition.Contract.ChallengeGracePeriodBlocks(&_RollupCoreTransition.CallOpts)
}

// ChallengeGracePeriodBlocks is a free data retrieval call binding the contract method 0x3be680ea.
//
// Solidity: function challengeGracePeriodBlocks() view returns(uint64)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) ChallengeGracePeriodBlocks() (uint64, error) {
	return _RollupCoreTransition.Contract.ChallengeGracePeriodBlocks(&_RollupCoreTransition.CallOpts)
}

// ChallengeManager is a free data retrieval call binding the contract method 0x023a96fe.
//
// Solidity: function challengeManager() view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionCaller) ChallengeManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "challengeManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ChallengeManager is a free data retrieval call binding the contract method 0x023a96fe.
//
// Solidity: function challengeManager() view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionSession) ChallengeManager() (common.Address, error) {
	return _RollupCoreTransition.Contract.ChallengeManager(&_RollupCoreTransition.CallOpts)
}

// ChallengeManager is a free data retrieval call binding the contract method 0x023a96fe.
//
// Solidity: function challengeManager() view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) ChallengeManager() (common.Address, error) {
	return _RollupCoreTransition.Contract.ChallengeManager(&_RollupCoreTransition.CallOpts)
}

// ConfirmPeriodBlocks is a free data retrieval call binding the contract method 0x2e7acfa6.
//
// Solidity: function confirmPeriodBlocks() view returns(uint64)
func (_RollupCoreTransition *RollupCoreTransitionCaller) ConfirmPeriodBlocks(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "confirmPeriodBlocks")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// ConfirmPeriodBlocks is a free data retrieval call binding the contract method 0x2e7acfa6.
//
// Solidity: function confirmPeriodBlocks() view returns(uint64)
func (_RollupCoreTransition *RollupCoreTransitionSession) ConfirmPeriodBlocks() (uint64, error) {
	return _RollupCoreTransition.Contract.ConfirmPeriodBlocks(&_RollupCoreTransition.CallOpts)
}

// ConfirmPeriodBlocks is a free data retrieval call binding the contract method 0x2e7acfa6.
//
// Solidity: function confirmPeriodBlocks() view returns(uint64)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) ConfirmPeriodBlocks() (uint64, error) {
	return _RollupCoreTransition.Contract.ConfirmPeriodBlocks(&_RollupCoreTransition.CallOpts)
}

// GenesisAssertionHash is a free data retrieval call binding the contract method 0x353325e0.
//
// Solidity: function genesisAssertionHash() pure returns(bytes32)
func (_RollupCoreTransition *RollupCoreTransitionCaller) GenesisAssertionHash(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "genesisAssertionHash")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GenesisAssertionHash is a free data retrieval call binding the contract method 0x353325e0.
//
// Solidity: function genesisAssertionHash() pure returns(bytes32)
func (_RollupCoreTransition *RollupCoreTransitionSession) GenesisAssertionHash() ([32]byte, error) {
	return _RollupCoreTransition.Contract.GenesisAssertionHash(&_RollupCoreTransition.CallOpts)
}

// GenesisAssertionHash is a free data retrieval call binding the contract method 0x353325e0.
//
// Solidity: function genesisAssertionHash() pure returns(bytes32)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) GenesisAssertionHash() ([32]byte, error) {
	return _RollupCoreTransition.Contract.GenesisAssertionHash(&_RollupCoreTransition.CallOpts)
}

// GetAssertion is a free data retrieval call binding the contract method 0x88302884.
//
// Solidity: function getAssertion(bytes32 assertionHash) view returns((uint64,uint64,uint64,bool,uint8,bytes32))
func (_RollupCoreTransition *RollupCoreTransitionCaller) GetAssertion(opts *bind.CallOpts, assertionHash [32]byte) (AssertionNode, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "getAssertion", assertionHash)

	if err != nil {
		return *new(AssertionNode), err
	}

	out0 := *abi.ConvertType(out[0], new(AssertionNode)).(*AssertionNode)

	return out0, err

}

// GetAssertion is a free data retrieval call binding the contract method 0x88302884.
//
// Solidity: function getAssertion(bytes32 assertionHash) view returns((uint64,uint64,uint64,bool,uint8,bytes32))
func (_RollupCoreTransition *RollupCoreTransitionSession) GetAssertion(assertionHash [32]byte) (AssertionNode, error) {
	return _RollupCoreTransition.Contract.GetAssertion(&_RollupCoreTransition.CallOpts, assertionHash)
}

// GetAssertion is a free data retrieval call binding the contract method 0x88302884.
//
// Solidity: function getAssertion(bytes32 assertionHash) view returns((uint64,uint64,uint64,bool,uint8,bytes32))
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) GetAssertion(assertionHash [32]byte) (AssertionNode, error) {
	return _RollupCoreTransition.Contract.GetAssertion(&_RollupCoreTransition.CallOpts, assertionHash)
}

// GetAssertionCreationBlockForLogLookup is a free data retrieval call binding the contract method 0x13c56ca7.
//
// Solidity: function getAssertionCreationBlockForLogLookup(bytes32 assertionHash) view returns(uint256)
func (_RollupCoreTransition *RollupCoreTransitionCaller) GetAssertionCreationBlockForLogLookup(opts *bind.CallOpts, assertionHash [32]byte) (*big.Int, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "getAssertionCreationBlockForLogLookup", assertionHash)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetAssertionCreationBlockForLogLookup is a free data retrieval call binding the contract method 0x13c56ca7.
//
// Solidity: function getAssertionCreationBlockForLogLookup(bytes32 assertionHash) view returns(uint256)
func (_RollupCoreTransition *RollupCoreTransitionSession) GetAssertionCreationBlockForLogLookup(assertionHash [32]byte) (*big.Int, error) {
	return _RollupCoreTransition.Contract.GetAssertionCreationBlockForLogLookup(&_RollupCoreTransition.CallOpts, assertionHash)
}

// GetAssertionCreationBlockForLogLookup is a free data retrieval call binding the contract method 0x13c56ca7.
//
// Solidity: function getAssertionCreationBlockForLogLookup(bytes32 assertionHash) view returns(uint256)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) GetAssertionCreationBlockForLogLookup(assertionHash [32]byte) (*big.Int, error) {
	return _RollupCoreTransition.Contract.GetAssertionCreationBlockForLogLookup(&_RollupCoreTransition.CallOpts, assertionHash)
}

// GetFirstChildCreationBlock is a free data retrieval call binding the contract method 0x11715585.
//
// Solidity: function getFirstChildCreationBlock(bytes32 assertionHash) view returns(uint64)
func (_RollupCoreTransition *RollupCoreTransitionCaller) GetFirstChildCreationBlock(opts *bind.CallOpts, assertionHash [32]byte) (uint64, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "getFirstChildCreationBlock", assertionHash)

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// GetFirstChildCreationBlock is a free data retrieval call binding the contract method 0x11715585.
//
// Solidity: function getFirstChildCreationBlock(bytes32 assertionHash) view returns(uint64)
func (_RollupCoreTransition *RollupCoreTransitionSession) GetFirstChildCreationBlock(assertionHash [32]byte) (uint64, error) {
	return _RollupCoreTransition.Contract.GetFirstChildCreationBlock(&_RollupCoreTransition.CallOpts, assertionHash)
}

// GetFirstChildCreationBlock is a free data retrieval call binding the contract method 0x11715585.
//
// Solidity: function getFirstChildCreationBlock(bytes32 assertionHash) view returns(uint64)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) GetFirstChildCreationBlock(assertionHash [32]byte) (uint64, error) {
	return _RollupCoreTransition.Contract.GetFirstChildCreationBlock(&_RollupCoreTransition.CallOpts, assertionHash)
}

// GetSecondChildCreationBlock is a free data retrieval call binding the contract method 0x56bbc9e6.
//
// Solidity: function getSecondChildCreationBlock(bytes32 assertionHash) view returns(uint64)
func (_RollupCoreTransition *RollupCoreTransitionCaller) GetSecondChildCreationBlock(opts *bind.CallOpts, assertionHash [32]byte) (uint64, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "getSecondChildCreationBlock", assertionHash)

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// GetSecondChildCreationBlock is a free data retrieval call binding the contract method 0x56bbc9e6.
//
// Solidity: function getSecondChildCreationBlock(bytes32 assertionHash) view returns(uint64)
func (_RollupCoreTransition *RollupCoreTransitionSession) GetSecondChildCreationBlock(assertionHash [32]byte) (uint64, error) {
	return _RollupCoreTransition.Contract.GetSecondChildCreationBlock(&_RollupCoreTransition.CallOpts, assertionHash)
}

// GetSecondChildCreationBlock is a free data retrieval call binding the contract method 0x56bbc9e6.
//
// Solidity: function getSecondChildCreationBlock(bytes32 assertionHash) view returns(uint64)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) GetSecondChildCreationBlock(assertionHash [32]byte) (uint64, error) {
	return _RollupCoreTransition.Contract.GetSecondChildCreationBlock(&_RollupCoreTransition.CallOpts, assertionHash)
}

// GetStaker is a free data retrieval call binding the contract method 0xa23c44b1.
//
// Solidity: function getStaker(address staker) view returns((uint256,bytes32,uint64,bool,address))
func (_RollupCoreTransition *RollupCoreTransitionCaller) GetStaker(opts *bind.CallOpts, staker common.Address) (IRollupCoreStaker, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "getStaker", staker)

	if err != nil {
		return *new(IRollupCoreStaker), err
	}

	out0 := *abi.ConvertType(out[0], new(IRollupCoreStaker)).(*IRollupCoreStaker)

	return out0, err

}

// GetStaker is a free data retrieval call binding the contract method 0xa23c44b1.
//
// Solidity: function getStaker(address staker) view returns((uint256,bytes32,uint64,bool,address))
func (_RollupCoreTransition *RollupCoreTransitionSession) GetStaker(staker common.Address) (IRollupCoreStaker, error) {
	return _RollupCoreTransition.Contract.GetStaker(&_RollupCoreTransition.CallOpts, staker)
}

// GetStaker is a free data retrieval call binding the contract method 0xa23c44b1.
//
// Solidity: function getStaker(address staker) view returns((uint256,bytes32,uint64,bool,address))
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) GetStaker(staker common.Address) (IRollupCoreStaker, error) {
	return _RollupCoreTransition.Contract.GetStaker(&_RollupCoreTransition.CallOpts, staker)
}

// GetStakerAddress is a free data retrieval call binding the contract method 0x6ddd3744.
//
// Solidity: function getStakerAddress(uint64 stakerNum) view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionCaller) GetStakerAddress(opts *bind.CallOpts, stakerNum uint64) (common.Address, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "getStakerAddress", stakerNum)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetStakerAddress is a free data retrieval call binding the contract method 0x6ddd3744.
//
// Solidity: function getStakerAddress(uint64 stakerNum) view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionSession) GetStakerAddress(stakerNum uint64) (common.Address, error) {
	return _RollupCoreTransition.Contract.GetStakerAddress(&_RollupCoreTransition.CallOpts, stakerNum)
}

// GetStakerAddress is a free data retrieval call binding the contract method 0x6ddd3744.
//
// Solidity: function getStakerAddress(uint64 stakerNum) view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) GetStakerAddress(stakerNum uint64) (common.Address, error) {
	return _RollupCoreTransition.Contract.GetStakerAddress(&_RollupCoreTransition.CallOpts, stakerNum)
}

// GetValidators is a free data retrieval call binding the contract method 0xb7ab4db5.
//
// Solidity: function getValidators() view returns(address[])
func (_RollupCoreTransition *RollupCoreTransitionCaller) GetValidators(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "getValidators")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetValidators is a free data retrieval call binding the contract method 0xb7ab4db5.
//
// Solidity: function getValidators() view returns(address[])
func (_RollupCoreTransition *RollupCoreTransitionSession) GetValidators() ([]common.Address, error) {
	return _RollupCoreTransition.Contract.GetValidators(&_RollupCoreTransition.CallOpts)
}

// GetValidators is a free data retrieval call binding the contract method 0xb7ab4db5.
//
// Solidity: function getValidators() view returns(address[])
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) GetValidators() ([]common.Address, error) {
	return _RollupCoreTransition.Contract.GetValidators(&_RollupCoreTransition.CallOpts)
}

// Inbox is a free data retrieval call binding the contract method 0xfb0e722b.
//
// Solidity: function inbox() view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionCaller) Inbox(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "inbox")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Inbox is a free data retrieval call binding the contract method 0xfb0e722b.
//
// Solidity: function inbox() view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionSession) Inbox() (common.Address, error) {
	return _RollupCoreTransition.Contract.Inbox(&_RollupCoreTransition.CallOpts)
}

// Inbox is a free data retrieval call binding the contract method 0xfb0e722b.
//
// Solidity: function inbox() view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) Inbox() (common.Address, error) {
	return _RollupCoreTransition.Contract.Inbox(&_RollupCoreTransition.CallOpts)
}

// IsFirstChild is a free data retrieval call binding the contract method 0x30836228.
//
// Solidity: function isFirstChild(bytes32 assertionHash) view returns(bool)
func (_RollupCoreTransition *RollupCoreTransitionCaller) IsFirstChild(opts *bind.CallOpts, assertionHash [32]byte) (bool, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "isFirstChild", assertionHash)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsFirstChild is a free data retrieval call binding the contract method 0x30836228.
//
// Solidity: function isFirstChild(bytes32 assertionHash) view returns(bool)
func (_RollupCoreTransition *RollupCoreTransitionSession) IsFirstChild(assertionHash [32]byte) (bool, error) {
	return _RollupCoreTransition.Contract.IsFirstChild(&_RollupCoreTransition.CallOpts, assertionHash)
}

// IsFirstChild is a free data retrieval call binding the contract method 0x30836228.
//
// Solidity: function isFirstChild(bytes32 assertionHash) view returns(bool)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) IsFirstChild(assertionHash [32]byte) (bool, error) {
	return _RollupCoreTransition.Contract.IsFirstChild(&_RollupCoreTransition.CallOpts, assertionHash)
}

// IsPending is a free data retrieval call binding the contract method 0xe531d8c7.
//
// Solidity: function isPending(bytes32 assertionHash) view returns(bool)
func (_RollupCoreTransition *RollupCoreTransitionCaller) IsPending(opts *bind.CallOpts, assertionHash [32]byte) (bool, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "isPending", assertionHash)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsPending is a free data retrieval call binding the contract method 0xe531d8c7.
//
// Solidity: function isPending(bytes32 assertionHash) view returns(bool)
func (_RollupCoreTransition *RollupCoreTransitionSession) IsPending(assertionHash [32]byte) (bool, error) {
	return _RollupCoreTransition.Contract.IsPending(&_RollupCoreTransition.CallOpts, assertionHash)
}

// IsPending is a free data retrieval call binding the contract method 0xe531d8c7.
//
// Solidity: function isPending(bytes32 assertionHash) view returns(bool)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) IsPending(assertionHash [32]byte) (bool, error) {
	return _RollupCoreTransition.Contract.IsPending(&_RollupCoreTransition.CallOpts, assertionHash)
}

// IsStaked is a free data retrieval call binding the contract method 0x6177fd18.
//
// Solidity: function isStaked(address staker) view returns(bool)
func (_RollupCoreTransition *RollupCoreTransitionCaller) IsStaked(opts *bind.CallOpts, staker common.Address) (bool, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "isStaked", staker)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsStaked is a free data retrieval call binding the contract method 0x6177fd18.
//
// Solidity: function isStaked(address staker) view returns(bool)
func (_RollupCoreTransition *RollupCoreTransitionSession) IsStaked(staker common.Address) (bool, error) {
	return _RollupCoreTransition.Contract.IsStaked(&_RollupCoreTransition.CallOpts, staker)
}

// IsStaked is a free data retrieval call binding the contract method 0x6177fd18.
//
// Solidity: function isStaked(address staker) view returns(bool)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) IsStaked(staker common.Address) (bool, error) {
	return _RollupCoreTransition.Contract.IsStaked(&_RollupCoreTransition.CallOpts, staker)
}

// IsValidator is a free data retrieval call binding the contract method 0xfacd743b.
//
// Solidity: function isValidator(address validator) view returns(bool)
func (_RollupCoreTransition *RollupCoreTransitionCaller) IsValidator(opts *bind.CallOpts, validator common.Address) (bool, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "isValidator", validator)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsValidator is a free data retrieval call binding the contract method 0xfacd743b.
//
// Solidity: function isValidator(address validator) view returns(bool)
func (_RollupCoreTransition *RollupCoreTransitionSession) IsValidator(validator common.Address) (bool, error) {
	return _RollupCoreTransition.Contract.IsValidator(&_RollupCoreTransition.CallOpts, validator)
}

// IsValidator is a free data retrieval call binding the contract method 0xfacd743b.
//
// Solidity: function isValidator(address validator) view returns(bool)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) IsValidator(validator common.Address) (bool, error) {
	return _RollupCoreTransition.Contract.IsValidator(&_RollupCoreTransition.CallOpts, validator)
}

// LatestConfirmed is a free data retrieval call binding the contract method 0x65f7f80d.
//
// Solidity: function latestConfirmed() view returns(bytes32)
func (_RollupCoreTransition *RollupCoreTransitionCaller) LatestConfirmed(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "latestConfirmed")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// LatestConfirmed is a free data retrieval call binding the contract method 0x65f7f80d.
//
// Solidity: function latestConfirmed() view returns(bytes32)
func (_RollupCoreTransition *RollupCoreTransitionSession) LatestConfirmed() ([32]byte, error) {
	return _RollupCoreTransition.Contract.LatestConfirmed(&_RollupCoreTransition.CallOpts)
}

// LatestConfirmed is a free data retrieval call binding the contract method 0x65f7f80d.
//
// Solidity: function latestConfirmed() view returns(bytes32)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) LatestConfirmed() ([32]byte, error) {
	return _RollupCoreTransition.Contract.LatestConfirmed(&_RollupCoreTransition.CallOpts)
}

// LatestStakedAssertion is a free data retrieval call binding the contract method 0x2abdd230.
//
// Solidity: function latestStakedAssertion(address staker) view returns(bytes32)
func (_RollupCoreTransition *RollupCoreTransitionCaller) LatestStakedAssertion(opts *bind.CallOpts, staker common.Address) ([32]byte, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "latestStakedAssertion", staker)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// LatestStakedAssertion is a free data retrieval call binding the contract method 0x2abdd230.
//
// Solidity: function latestStakedAssertion(address staker) view returns(bytes32)
func (_RollupCoreTransition *RollupCoreTransitionSession) LatestStakedAssertion(staker common.Address) ([32]byte, error) {
	return _RollupCoreTransition.Contract.LatestStakedAssertion(&_RollupCoreTransition.CallOpts, staker)
}

// LatestStakedAssertion is a free data retrieval call binding the contract method 0x2abdd230.
//
// Solidity: function latestStakedAssertion(address staker) view returns(bytes32)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) LatestStakedAssertion(staker common.Address) ([32]byte, error) {
	return _RollupCoreTransition.Contract.LatestStakedAssertion(&_RollupCoreTransition.CallOpts, staker)
}

// LoserStakeEscrow is a free data retrieval call binding the contract method 0xf065de3f.
//
// Solidity: function loserStakeEscrow() view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionCaller) LoserStakeEscrow(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "loserStakeEscrow")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// LoserStakeEscrow is a free data retrieval call binding the contract method 0xf065de3f.
//
// Solidity: function loserStakeEscrow() view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionSession) LoserStakeEscrow() (common.Address, error) {
	return _RollupCoreTransition.Contract.LoserStakeEscrow(&_RollupCoreTransition.CallOpts)
}

// LoserStakeEscrow is a free data retrieval call binding the contract method 0xf065de3f.
//
// Solidity: function loserStakeEscrow() view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) LoserStakeEscrow() (common.Address, error) {
	return _RollupCoreTransition.Contract.LoserStakeEscrow(&_RollupCoreTransition.CallOpts)
}

// MelConfig is a free data retrieval call binding the contract method 0xfe1902f5.
//
// Solidity: function melConfig() view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionCaller) MelConfig(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "melConfig")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// MelConfig is a free data retrieval call binding the contract method 0xfe1902f5.
//
// Solidity: function melConfig() view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionSession) MelConfig() (common.Address, error) {
	return _RollupCoreTransition.Contract.MelConfig(&_RollupCoreTransition.CallOpts)
}

// MelConfig is a free data retrieval call binding the contract method 0xfe1902f5.
//
// Solidity: function melConfig() view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) MelConfig() (common.Address, error) {
	return _RollupCoreTransition.Contract.MelConfig(&_RollupCoreTransition.CallOpts)
}

// MinimumAssertionPeriod is a free data retrieval call binding the contract method 0x45e38b64.
//
// Solidity: function minimumAssertionPeriod() view returns(uint256)
func (_RollupCoreTransition *RollupCoreTransitionCaller) MinimumAssertionPeriod(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "minimumAssertionPeriod")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MinimumAssertionPeriod is a free data retrieval call binding the contract method 0x45e38b64.
//
// Solidity: function minimumAssertionPeriod() view returns(uint256)
func (_RollupCoreTransition *RollupCoreTransitionSession) MinimumAssertionPeriod() (*big.Int, error) {
	return _RollupCoreTransition.Contract.MinimumAssertionPeriod(&_RollupCoreTransition.CallOpts)
}

// MinimumAssertionPeriod is a free data retrieval call binding the contract method 0x45e38b64.
//
// Solidity: function minimumAssertionPeriod() view returns(uint256)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) MinimumAssertionPeriod() (*big.Int, error) {
	return _RollupCoreTransition.Contract.MinimumAssertionPeriod(&_RollupCoreTransition.CallOpts)
}

// Outbox is a free data retrieval call binding the contract method 0xce11e6ab.
//
// Solidity: function outbox() view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionCaller) Outbox(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "outbox")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Outbox is a free data retrieval call binding the contract method 0xce11e6ab.
//
// Solidity: function outbox() view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionSession) Outbox() (common.Address, error) {
	return _RollupCoreTransition.Contract.Outbox(&_RollupCoreTransition.CallOpts)
}

// Outbox is a free data retrieval call binding the contract method 0xce11e6ab.
//
// Solidity: function outbox() view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) Outbox() (common.Address, error) {
	return _RollupCoreTransition.Contract.Outbox(&_RollupCoreTransition.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_RollupCoreTransition *RollupCoreTransitionCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_RollupCoreTransition *RollupCoreTransitionSession) Paused() (bool, error) {
	return _RollupCoreTransition.Contract.Paused(&_RollupCoreTransition.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) Paused() (bool, error) {
	return _RollupCoreTransition.Contract.Paused(&_RollupCoreTransition.CallOpts)
}

// RollupDeploymentBlock is a free data retrieval call binding the contract method 0x1b1689e9.
//
// Solidity: function rollupDeploymentBlock() view returns(uint256)
func (_RollupCoreTransition *RollupCoreTransitionCaller) RollupDeploymentBlock(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "rollupDeploymentBlock")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RollupDeploymentBlock is a free data retrieval call binding the contract method 0x1b1689e9.
//
// Solidity: function rollupDeploymentBlock() view returns(uint256)
func (_RollupCoreTransition *RollupCoreTransitionSession) RollupDeploymentBlock() (*big.Int, error) {
	return _RollupCoreTransition.Contract.RollupDeploymentBlock(&_RollupCoreTransition.CallOpts)
}

// RollupDeploymentBlock is a free data retrieval call binding the contract method 0x1b1689e9.
//
// Solidity: function rollupDeploymentBlock() view returns(uint256)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) RollupDeploymentBlock() (*big.Int, error) {
	return _RollupCoreTransition.Contract.RollupDeploymentBlock(&_RollupCoreTransition.CallOpts)
}

// RollupEventInbox is a free data retrieval call binding the contract method 0xaa38a6e7.
//
// Solidity: function rollupEventInbox() view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionCaller) RollupEventInbox(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "rollupEventInbox")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// RollupEventInbox is a free data retrieval call binding the contract method 0xaa38a6e7.
//
// Solidity: function rollupEventInbox() view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionSession) RollupEventInbox() (common.Address, error) {
	return _RollupCoreTransition.Contract.RollupEventInbox(&_RollupCoreTransition.CallOpts)
}

// RollupEventInbox is a free data retrieval call binding the contract method 0xaa38a6e7.
//
// Solidity: function rollupEventInbox() view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) RollupEventInbox() (common.Address, error) {
	return _RollupCoreTransition.Contract.RollupEventInbox(&_RollupCoreTransition.CallOpts)
}

// SequencerInbox is a free data retrieval call binding the contract method 0xee35f327.
//
// Solidity: function sequencerInbox() view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionCaller) SequencerInbox(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "sequencerInbox")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// SequencerInbox is a free data retrieval call binding the contract method 0xee35f327.
//
// Solidity: function sequencerInbox() view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionSession) SequencerInbox() (common.Address, error) {
	return _RollupCoreTransition.Contract.SequencerInbox(&_RollupCoreTransition.CallOpts)
}

// SequencerInbox is a free data retrieval call binding the contract method 0xee35f327.
//
// Solidity: function sequencerInbox() view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) SequencerInbox() (common.Address, error) {
	return _RollupCoreTransition.Contract.SequencerInbox(&_RollupCoreTransition.CallOpts)
}

// StakeToken is a free data retrieval call binding the contract method 0x51ed6a30.
//
// Solidity: function stakeToken() view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionCaller) StakeToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "stakeToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// StakeToken is a free data retrieval call binding the contract method 0x51ed6a30.
//
// Solidity: function stakeToken() view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionSession) StakeToken() (common.Address, error) {
	return _RollupCoreTransition.Contract.StakeToken(&_RollupCoreTransition.CallOpts)
}

// StakeToken is a free data retrieval call binding the contract method 0x51ed6a30.
//
// Solidity: function stakeToken() view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) StakeToken() (common.Address, error) {
	return _RollupCoreTransition.Contract.StakeToken(&_RollupCoreTransition.CallOpts)
}

// StakerCount is a free data retrieval call binding the contract method 0xdff69787.
//
// Solidity: function stakerCount() view returns(uint64)
func (_RollupCoreTransition *RollupCoreTransitionCaller) StakerCount(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "stakerCount")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// StakerCount is a free data retrieval call binding the contract method 0xdff69787.
//
// Solidity: function stakerCount() view returns(uint64)
func (_RollupCoreTransition *RollupCoreTransitionSession) StakerCount() (uint64, error) {
	return _RollupCoreTransition.Contract.StakerCount(&_RollupCoreTransition.CallOpts)
}

// StakerCount is a free data retrieval call binding the contract method 0xdff69787.
//
// Solidity: function stakerCount() view returns(uint64)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) StakerCount() (uint64, error) {
	return _RollupCoreTransition.Contract.StakerCount(&_RollupCoreTransition.CallOpts)
}

// TotalWithdrawableFunds is a free data retrieval call binding the contract method 0x71ef232c.
//
// Solidity: function totalWithdrawableFunds() view returns(uint256)
func (_RollupCoreTransition *RollupCoreTransitionCaller) TotalWithdrawableFunds(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "totalWithdrawableFunds")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalWithdrawableFunds is a free data retrieval call binding the contract method 0x71ef232c.
//
// Solidity: function totalWithdrawableFunds() view returns(uint256)
func (_RollupCoreTransition *RollupCoreTransitionSession) TotalWithdrawableFunds() (*big.Int, error) {
	return _RollupCoreTransition.Contract.TotalWithdrawableFunds(&_RollupCoreTransition.CallOpts)
}

// TotalWithdrawableFunds is a free data retrieval call binding the contract method 0x71ef232c.
//
// Solidity: function totalWithdrawableFunds() view returns(uint256)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) TotalWithdrawableFunds() (*big.Int, error) {
	return _RollupCoreTransition.Contract.TotalWithdrawableFunds(&_RollupCoreTransition.CallOpts)
}

// ValidateAssertionHash is a free data retrieval call binding the contract method 0xe51019a6.
//
// Solidity: function validateAssertionHash(bytes32 assertionHash, ((bytes32[2],uint64[2]),uint8,bytes32) state, bytes32 prevAssertionHash, bytes32 inboxAcc) pure returns()
func (_RollupCoreTransition *RollupCoreTransitionCaller) ValidateAssertionHash(opts *bind.CallOpts, assertionHash [32]byte, state AssertionState, prevAssertionHash [32]byte, inboxAcc [32]byte) error {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "validateAssertionHash", assertionHash, state, prevAssertionHash, inboxAcc)

	if err != nil {
		return err
	}

	return err

}

// ValidateAssertionHash is a free data retrieval call binding the contract method 0xe51019a6.
//
// Solidity: function validateAssertionHash(bytes32 assertionHash, ((bytes32[2],uint64[2]),uint8,bytes32) state, bytes32 prevAssertionHash, bytes32 inboxAcc) pure returns()
func (_RollupCoreTransition *RollupCoreTransitionSession) ValidateAssertionHash(assertionHash [32]byte, state AssertionState, prevAssertionHash [32]byte, inboxAcc [32]byte) error {
	return _RollupCoreTransition.Contract.ValidateAssertionHash(&_RollupCoreTransition.CallOpts, assertionHash, state, prevAssertionHash, inboxAcc)
}

// ValidateAssertionHash is a free data retrieval call binding the contract method 0xe51019a6.
//
// Solidity: function validateAssertionHash(bytes32 assertionHash, ((bytes32[2],uint64[2]),uint8,bytes32) state, bytes32 prevAssertionHash, bytes32 inboxAcc) pure returns()
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) ValidateAssertionHash(assertionHash [32]byte, state AssertionState, prevAssertionHash [32]byte, inboxAcc [32]byte) error {
	return _RollupCoreTransition.Contract.ValidateAssertionHash(&_RollupCoreTransition.CallOpts, assertionHash, state, prevAssertionHash, inboxAcc)
}

// ValidateConfig04972af9 is a free data retrieval call binding the contract method 0x04972af9.
//
// Solidity: function validateConfig(bytes32 assertionHash, (bytes32,uint256,address,uint64,uint64) configData) view returns()
func (_RollupCoreTransition *RollupCoreTransitionCaller) ValidateConfig04972af9(opts *bind.CallOpts, assertionHash [32]byte, configData LegacyConfigData) error {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "validateConfig", assertionHash, configData)

	if err != nil {
		return err
	}

	return err

}

// ValidateConfig04972af9 is a free data retrieval call binding the contract method 0x04972af9.
//
// Solidity: function validateConfig(bytes32 assertionHash, (bytes32,uint256,address,uint64,uint64) configData) view returns()
func (_RollupCoreTransition *RollupCoreTransitionSession) ValidateConfig04972af9(assertionHash [32]byte, configData LegacyConfigData) error {
	return _RollupCoreTransition.Contract.ValidateConfig04972af9(&_RollupCoreTransition.CallOpts, assertionHash, configData)
}

// ValidateConfig04972af9 is a free data retrieval call binding the contract method 0x04972af9.
//
// Solidity: function validateConfig(bytes32 assertionHash, (bytes32,uint256,address,uint64,uint64) configData) view returns()
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) ValidateConfig04972af9(assertionHash [32]byte, configData LegacyConfigData) error {
	return _RollupCoreTransition.Contract.ValidateConfig04972af9(&_RollupCoreTransition.CallOpts, assertionHash, configData)
}

// ValidateConfigd13666eb is a free data retrieval call binding the contract method 0xd13666eb.
//
// Solidity: function validateConfig(bytes32 assertionHash, (bytes32,uint256,address,uint64,bytes32) configData) view returns()
func (_RollupCoreTransition *RollupCoreTransitionCaller) ValidateConfigd13666eb(opts *bind.CallOpts, assertionHash [32]byte, configData ConfigData) error {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "validateConfig0", assertionHash, configData)

	if err != nil {
		return err
	}

	return err

}

// ValidateConfigd13666eb is a free data retrieval call binding the contract method 0xd13666eb.
//
// Solidity: function validateConfig(bytes32 assertionHash, (bytes32,uint256,address,uint64,bytes32) configData) view returns()
func (_RollupCoreTransition *RollupCoreTransitionSession) ValidateConfigd13666eb(assertionHash [32]byte, configData ConfigData) error {
	return _RollupCoreTransition.Contract.ValidateConfigd13666eb(&_RollupCoreTransition.CallOpts, assertionHash, configData)
}

// ValidateConfigd13666eb is a free data retrieval call binding the contract method 0xd13666eb.
//
// Solidity: function validateConfig(bytes32 assertionHash, (bytes32,uint256,address,uint64,bytes32) configData) view returns()
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) ValidateConfigd13666eb(assertionHash [32]byte, configData ConfigData) error {
	return _RollupCoreTransition.Contract.ValidateConfigd13666eb(&_RollupCoreTransition.CallOpts, assertionHash, configData)
}

// ValidatorAfkBlocks is a free data retrieval call binding the contract method 0xe6b3082c.
//
// Solidity: function validatorAfkBlocks() view returns(uint64)
func (_RollupCoreTransition *RollupCoreTransitionCaller) ValidatorAfkBlocks(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "validatorAfkBlocks")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// ValidatorAfkBlocks is a free data retrieval call binding the contract method 0xe6b3082c.
//
// Solidity: function validatorAfkBlocks() view returns(uint64)
func (_RollupCoreTransition *RollupCoreTransitionSession) ValidatorAfkBlocks() (uint64, error) {
	return _RollupCoreTransition.Contract.ValidatorAfkBlocks(&_RollupCoreTransition.CallOpts)
}

// ValidatorAfkBlocks is a free data retrieval call binding the contract method 0xe6b3082c.
//
// Solidity: function validatorAfkBlocks() view returns(uint64)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) ValidatorAfkBlocks() (uint64, error) {
	return _RollupCoreTransition.Contract.ValidatorAfkBlocks(&_RollupCoreTransition.CallOpts)
}

// ValidatorWalletCreator is a free data retrieval call binding the contract method 0xbc45e0ae.
//
// Solidity: function validatorWalletCreator() view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionCaller) ValidatorWalletCreator(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "validatorWalletCreator")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ValidatorWalletCreator is a free data retrieval call binding the contract method 0xbc45e0ae.
//
// Solidity: function validatorWalletCreator() view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionSession) ValidatorWalletCreator() (common.Address, error) {
	return _RollupCoreTransition.Contract.ValidatorWalletCreator(&_RollupCoreTransition.CallOpts)
}

// ValidatorWalletCreator is a free data retrieval call binding the contract method 0xbc45e0ae.
//
// Solidity: function validatorWalletCreator() view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) ValidatorWalletCreator() (common.Address, error) {
	return _RollupCoreTransition.Contract.ValidatorWalletCreator(&_RollupCoreTransition.CallOpts)
}

// ValidatorWhitelistDisabled is a free data retrieval call binding the contract method 0x12ab3d3b.
//
// Solidity: function validatorWhitelistDisabled() view returns(bool)
func (_RollupCoreTransition *RollupCoreTransitionCaller) ValidatorWhitelistDisabled(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "validatorWhitelistDisabled")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// ValidatorWhitelistDisabled is a free data retrieval call binding the contract method 0x12ab3d3b.
//
// Solidity: function validatorWhitelistDisabled() view returns(bool)
func (_RollupCoreTransition *RollupCoreTransitionSession) ValidatorWhitelistDisabled() (bool, error) {
	return _RollupCoreTransition.Contract.ValidatorWhitelistDisabled(&_RollupCoreTransition.CallOpts)
}

// ValidatorWhitelistDisabled is a free data retrieval call binding the contract method 0x12ab3d3b.
//
// Solidity: function validatorWhitelistDisabled() view returns(bool)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) ValidatorWhitelistDisabled() (bool, error) {
	return _RollupCoreTransition.Contract.ValidatorWhitelistDisabled(&_RollupCoreTransition.CallOpts)
}

// WasmModuleRoot is a free data retrieval call binding the contract method 0x8ee1a126.
//
// Solidity: function wasmModuleRoot() view returns(bytes32)
func (_RollupCoreTransition *RollupCoreTransitionCaller) WasmModuleRoot(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "wasmModuleRoot")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// WasmModuleRoot is a free data retrieval call binding the contract method 0x8ee1a126.
//
// Solidity: function wasmModuleRoot() view returns(bytes32)
func (_RollupCoreTransition *RollupCoreTransitionSession) WasmModuleRoot() ([32]byte, error) {
	return _RollupCoreTransition.Contract.WasmModuleRoot(&_RollupCoreTransition.CallOpts)
}

// WasmModuleRoot is a free data retrieval call binding the contract method 0x8ee1a126.
//
// Solidity: function wasmModuleRoot() view returns(bytes32)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) WasmModuleRoot() ([32]byte, error) {
	return _RollupCoreTransition.Contract.WasmModuleRoot(&_RollupCoreTransition.CallOpts)
}

// WithdrawableFunds is a free data retrieval call binding the contract method 0x2f30cabd.
//
// Solidity: function withdrawableFunds(address user) view returns(uint256)
func (_RollupCoreTransition *RollupCoreTransitionCaller) WithdrawableFunds(opts *bind.CallOpts, user common.Address) (*big.Int, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "withdrawableFunds", user)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// WithdrawableFunds is a free data retrieval call binding the contract method 0x2f30cabd.
//
// Solidity: function withdrawableFunds(address user) view returns(uint256)
func (_RollupCoreTransition *RollupCoreTransitionSession) WithdrawableFunds(user common.Address) (*big.Int, error) {
	return _RollupCoreTransition.Contract.WithdrawableFunds(&_RollupCoreTransition.CallOpts, user)
}

// WithdrawableFunds is a free data retrieval call binding the contract method 0x2f30cabd.
//
// Solidity: function withdrawableFunds(address user) view returns(uint256)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) WithdrawableFunds(user common.Address) (*big.Int, error) {
	return _RollupCoreTransition.Contract.WithdrawableFunds(&_RollupCoreTransition.CallOpts, user)
}

// WithdrawalAddress is a free data retrieval call binding the contract method 0x84728cd0.
//
// Solidity: function withdrawalAddress(address staker) view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionCaller) WithdrawalAddress(opts *bind.CallOpts, staker common.Address) (common.Address, error) {
	var out []interface{}
	err := _RollupCoreTransition.contract.Call(opts, &out, "withdrawalAddress", staker)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// WithdrawalAddress is a free data retrieval call binding the contract method 0x84728cd0.
//
// Solidity: function withdrawalAddress(address staker) view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionSession) WithdrawalAddress(staker common.Address) (common.Address, error) {
	return _RollupCoreTransition.Contract.WithdrawalAddress(&_RollupCoreTransition.CallOpts, staker)
}

// WithdrawalAddress is a free data retrieval call binding the contract method 0x84728cd0.
//
// Solidity: function withdrawalAddress(address staker) view returns(address)
func (_RollupCoreTransition *RollupCoreTransitionCallerSession) WithdrawalAddress(staker common.Address) (common.Address, error) {
	return _RollupCoreTransition.Contract.WithdrawalAddress(&_RollupCoreTransition.CallOpts, staker)
}

// RollupCoreTransitionAssertionConfirmedIterator is returned from FilterAssertionConfirmed and is used to iterate over the raw logs and unpacked data for AssertionConfirmed events raised by the RollupCoreTransition contract.
type RollupCoreTransitionAssertionConfirmedIterator struct {
	Event *RollupCoreTransitionAssertionConfirmed // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupCoreTransitionAssertionConfirmedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupCoreTransitionAssertionConfirmed)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupCoreTransitionAssertionConfirmed)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupCoreTransitionAssertionConfirmedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupCoreTransitionAssertionConfirmedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupCoreTransitionAssertionConfirmed represents a AssertionConfirmed event raised by the RollupCoreTransition contract.
type RollupCoreTransitionAssertionConfirmed struct {
	AssertionHash [32]byte
	BlockHash     [32]byte
	SendRoot      [32]byte
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterAssertionConfirmed is a free log retrieval operation binding the contract event 0xfc42829b29c259a7370ab56c8f69fce23b5f351a9ce151da453281993ec0090c.
//
// Solidity: event AssertionConfirmed(bytes32 indexed assertionHash, bytes32 blockHash, bytes32 sendRoot)
func (_RollupCoreTransition *RollupCoreTransitionFilterer) FilterAssertionConfirmed(opts *bind.FilterOpts, assertionHash [][32]byte) (*RollupCoreTransitionAssertionConfirmedIterator, error) {

	var assertionHashRule []interface{}
	for _, assertionHashItem := range assertionHash {
		assertionHashRule = append(assertionHashRule, assertionHashItem)
	}

	logs, sub, err := _RollupCoreTransition.contract.FilterLogs(opts, "AssertionConfirmed", assertionHashRule)
	if err != nil {
		return nil, err
	}
	return &RollupCoreTransitionAssertionConfirmedIterator{contract: _RollupCoreTransition.contract, event: "AssertionConfirmed", logs: logs, sub: sub}, nil
}

// WatchAssertionConfirmed is a free log subscription operation binding the contract event 0xfc42829b29c259a7370ab56c8f69fce23b5f351a9ce151da453281993ec0090c.
//
// Solidity: event AssertionConfirmed(bytes32 indexed assertionHash, bytes32 blockHash, bytes32 sendRoot)
func (_RollupCoreTransition *RollupCoreTransitionFilterer) WatchAssertionConfirmed(opts *bind.WatchOpts, sink chan<- *RollupCoreTransitionAssertionConfirmed, assertionHash [][32]byte) (event.Subscription, error) {

	var assertionHashRule []interface{}
	for _, assertionHashItem := range assertionHash {
		assertionHashRule = append(assertionHashRule, assertionHashItem)
	}

	logs, sub, err := _RollupCoreTransition.contract.WatchLogs(opts, "AssertionConfirmed", assertionHashRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupCoreTransitionAssertionConfirmed)
				if err := _RollupCoreTransition.contract.UnpackLog(event, "AssertionConfirmed", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseAssertionConfirmed is a log parse operation binding the contract event 0xfc42829b29c259a7370ab56c8f69fce23b5f351a9ce151da453281993ec0090c.
//
// Solidity: event AssertionConfirmed(bytes32 indexed assertionHash, bytes32 blockHash, bytes32 sendRoot)
func (_RollupCoreTransition *RollupCoreTransitionFilterer) ParseAssertionConfirmed(log types.Log) (*RollupCoreTransitionAssertionConfirmed, error) {
	event := new(RollupCoreTransitionAssertionConfirmed)
	if err := _RollupCoreTransition.contract.UnpackLog(event, "AssertionConfirmed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupCoreTransitionAssertionCreatedIterator is returned from FilterAssertionCreated and is used to iterate over the raw logs and unpacked data for AssertionCreated events raised by the RollupCoreTransition contract.
type RollupCoreTransitionAssertionCreatedIterator struct {
	Event *RollupCoreTransitionAssertionCreated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupCoreTransitionAssertionCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupCoreTransitionAssertionCreated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupCoreTransitionAssertionCreated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupCoreTransitionAssertionCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupCoreTransitionAssertionCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupCoreTransitionAssertionCreated represents a AssertionCreated event raised by the RollupCoreTransition contract.
type RollupCoreTransitionAssertionCreated struct {
	AssertionHash              [32]byte
	ParentAssertionHash        [32]byte
	Assertion                  LegacyAssertionInputs
	AfterInboxBatchAcc         [32]byte
	TargetParentChainBlockHash [32]byte
	WasmModuleRoot             [32]byte
	RequiredStake              *big.Int
	ChallengeManager           common.Address
	ConfirmPeriodBlocks        uint64
	Raw                        types.Log // Blockchain specific contextual infos
}

// FilterAssertionCreated is a free log retrieval operation binding the contract event 0xb59d3830618879267e8336eefb56e7a24ea84e444d5472721e556ee7ec6729ec.
//
// Solidity: event AssertionCreated(bytes32 indexed assertionHash, bytes32 indexed parentAssertionHash, ((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 afterInboxBatchAcc, bytes32 targetParentChainBlockHash, bytes32 wasmModuleRoot, uint256 requiredStake, address challengeManager, uint64 confirmPeriodBlocks)
func (_RollupCoreTransition *RollupCoreTransitionFilterer) FilterAssertionCreated(opts *bind.FilterOpts, assertionHash [][32]byte, parentAssertionHash [][32]byte) (*RollupCoreTransitionAssertionCreatedIterator, error) {

	var assertionHashRule []interface{}
	for _, assertionHashItem := range assertionHash {
		assertionHashRule = append(assertionHashRule, assertionHashItem)
	}
	var parentAssertionHashRule []interface{}
	for _, parentAssertionHashItem := range parentAssertionHash {
		parentAssertionHashRule = append(parentAssertionHashRule, parentAssertionHashItem)
	}

	logs, sub, err := _RollupCoreTransition.contract.FilterLogs(opts, "AssertionCreated", assertionHashRule, parentAssertionHashRule)
	if err != nil {
		return nil, err
	}
	return &RollupCoreTransitionAssertionCreatedIterator{contract: _RollupCoreTransition.contract, event: "AssertionCreated", logs: logs, sub: sub}, nil
}

// WatchAssertionCreated is a free log subscription operation binding the contract event 0xb59d3830618879267e8336eefb56e7a24ea84e444d5472721e556ee7ec6729ec.
//
// Solidity: event AssertionCreated(bytes32 indexed assertionHash, bytes32 indexed parentAssertionHash, ((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 afterInboxBatchAcc, bytes32 targetParentChainBlockHash, bytes32 wasmModuleRoot, uint256 requiredStake, address challengeManager, uint64 confirmPeriodBlocks)
func (_RollupCoreTransition *RollupCoreTransitionFilterer) WatchAssertionCreated(opts *bind.WatchOpts, sink chan<- *RollupCoreTransitionAssertionCreated, assertionHash [][32]byte, parentAssertionHash [][32]byte) (event.Subscription, error) {

	var assertionHashRule []interface{}
	for _, assertionHashItem := range assertionHash {
		assertionHashRule = append(assertionHashRule, assertionHashItem)
	}
	var parentAssertionHashRule []interface{}
	for _, parentAssertionHashItem := range parentAssertionHash {
		parentAssertionHashRule = append(parentAssertionHashRule, parentAssertionHashItem)
	}

	logs, sub, err := _RollupCoreTransition.contract.WatchLogs(opts, "AssertionCreated", assertionHashRule, parentAssertionHashRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupCoreTransitionAssertionCreated)
				if err := _RollupCoreTransition.contract.UnpackLog(event, "AssertionCreated", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseAssertionCreated is a log parse operation binding the contract event 0xb59d3830618879267e8336eefb56e7a24ea84e444d5472721e556ee7ec6729ec.
//
// Solidity: event AssertionCreated(bytes32 indexed assertionHash, bytes32 indexed parentAssertionHash, ((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 afterInboxBatchAcc, bytes32 targetParentChainBlockHash, bytes32 wasmModuleRoot, uint256 requiredStake, address challengeManager, uint64 confirmPeriodBlocks)
func (_RollupCoreTransition *RollupCoreTransitionFilterer) ParseAssertionCreated(log types.Log) (*RollupCoreTransitionAssertionCreated, error) {
	event := new(RollupCoreTransitionAssertionCreated)
	if err := _RollupCoreTransition.contract.UnpackLog(event, "AssertionCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupCoreTransitionAssertionCreated0Iterator is returned from FilterAssertionCreated0 and is used to iterate over the raw logs and unpacked data for AssertionCreated0 events raised by the RollupCoreTransition contract.
type RollupCoreTransitionAssertionCreated0Iterator struct {
	Event *RollupCoreTransitionAssertionCreated0 // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupCoreTransitionAssertionCreated0Iterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupCoreTransitionAssertionCreated0)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupCoreTransitionAssertionCreated0)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupCoreTransitionAssertionCreated0Iterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupCoreTransitionAssertionCreated0Iterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupCoreTransitionAssertionCreated0 represents a AssertionCreated0 event raised by the RollupCoreTransition contract.
type RollupCoreTransitionAssertionCreated0 struct {
	AssertionHash              [32]byte
	ParentAssertionHash        [32]byte
	Assertion                  AssertionInputs
	AfterInboxBatchAcc         [32]byte
	TargetParentChainBlockHash [32]byte
	WasmModuleRoot             [32]byte
	RequiredStake              *big.Int
	ChallengeManager           common.Address
	ConfirmPeriodBlocks        uint64
	Raw                        types.Log // Blockchain specific contextual infos
}

// FilterAssertionCreated0 is a free log retrieval operation binding the contract event 0x696f7b9b169d9a1fff13668d9a4797e1db36c4adbb654ae44068c489081ecf2d.
//
// Solidity: event AssertionCreated(bytes32 indexed assertionHash, bytes32 indexed parentAssertionHash, ((bytes32,bytes32,(bytes32,uint256,address,uint64,bytes32)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 afterInboxBatchAcc, bytes32 targetParentChainBlockHash, bytes32 wasmModuleRoot, uint256 requiredStake, address challengeManager, uint64 confirmPeriodBlocks)
func (_RollupCoreTransition *RollupCoreTransitionFilterer) FilterAssertionCreated0(opts *bind.FilterOpts, assertionHash [][32]byte, parentAssertionHash [][32]byte) (*RollupCoreTransitionAssertionCreated0Iterator, error) {

	var assertionHashRule []interface{}
	for _, assertionHashItem := range assertionHash {
		assertionHashRule = append(assertionHashRule, assertionHashItem)
	}
	var parentAssertionHashRule []interface{}
	for _, parentAssertionHashItem := range parentAssertionHash {
		parentAssertionHashRule = append(parentAssertionHashRule, parentAssertionHashItem)
	}

	logs, sub, err := _RollupCoreTransition.contract.FilterLogs(opts, "AssertionCreated0", assertionHashRule, parentAssertionHashRule)
	if err != nil {
		return nil, err
	}
	return &RollupCoreTransitionAssertionCreated0Iterator{contract: _RollupCoreTransition.contract, event: "AssertionCreated0", logs: logs, sub: sub}, nil
}

// WatchAssertionCreated0 is a free log subscription operation binding the contract event 0x696f7b9b169d9a1fff13668d9a4797e1db36c4adbb654ae44068c489081ecf2d.
//
// Solidity: event AssertionCreated(bytes32 indexed assertionHash, bytes32 indexed parentAssertionHash, ((bytes32,bytes32,(bytes32,uint256,address,uint64,bytes32)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 afterInboxBatchAcc, bytes32 targetParentChainBlockHash, bytes32 wasmModuleRoot, uint256 requiredStake, address challengeManager, uint64 confirmPeriodBlocks)
func (_RollupCoreTransition *RollupCoreTransitionFilterer) WatchAssertionCreated0(opts *bind.WatchOpts, sink chan<- *RollupCoreTransitionAssertionCreated0, assertionHash [][32]byte, parentAssertionHash [][32]byte) (event.Subscription, error) {

	var assertionHashRule []interface{}
	for _, assertionHashItem := range assertionHash {
		assertionHashRule = append(assertionHashRule, assertionHashItem)
	}
	var parentAssertionHashRule []interface{}
	for _, parentAssertionHashItem := range parentAssertionHash {
		parentAssertionHashRule = append(parentAssertionHashRule, parentAssertionHashItem)
	}

	logs, sub, err := _RollupCoreTransition.contract.WatchLogs(opts, "AssertionCreated0", assertionHashRule, parentAssertionHashRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupCoreTransitionAssertionCreated0)
				if err := _RollupCoreTransition.contract.UnpackLog(event, "AssertionCreated0", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseAssertionCreated0 is a log parse operation binding the contract event 0x696f7b9b169d9a1fff13668d9a4797e1db36c4adbb654ae44068c489081ecf2d.
//
// Solidity: event AssertionCreated(bytes32 indexed assertionHash, bytes32 indexed parentAssertionHash, ((bytes32,bytes32,(bytes32,uint256,address,uint64,bytes32)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 afterInboxBatchAcc, bytes32 targetParentChainBlockHash, bytes32 wasmModuleRoot, uint256 requiredStake, address challengeManager, uint64 confirmPeriodBlocks)
func (_RollupCoreTransition *RollupCoreTransitionFilterer) ParseAssertionCreated0(log types.Log) (*RollupCoreTransitionAssertionCreated0, error) {
	event := new(RollupCoreTransitionAssertionCreated0)
	if err := _RollupCoreTransition.contract.UnpackLog(event, "AssertionCreated0", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupCoreTransitionInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the RollupCoreTransition contract.
type RollupCoreTransitionInitializedIterator struct {
	Event *RollupCoreTransitionInitialized // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupCoreTransitionInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupCoreTransitionInitialized)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupCoreTransitionInitialized)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupCoreTransitionInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupCoreTransitionInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupCoreTransitionInitialized represents a Initialized event raised by the RollupCoreTransition contract.
type RollupCoreTransitionInitialized struct {
	Version uint8
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_RollupCoreTransition *RollupCoreTransitionFilterer) FilterInitialized(opts *bind.FilterOpts) (*RollupCoreTransitionInitializedIterator, error) {

	logs, sub, err := _RollupCoreTransition.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &RollupCoreTransitionInitializedIterator{contract: _RollupCoreTransition.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_RollupCoreTransition *RollupCoreTransitionFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *RollupCoreTransitionInitialized) (event.Subscription, error) {

	logs, sub, err := _RollupCoreTransition.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupCoreTransitionInitialized)
				if err := _RollupCoreTransition.contract.UnpackLog(event, "Initialized", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseInitialized is a log parse operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_RollupCoreTransition *RollupCoreTransitionFilterer) ParseInitialized(log types.Log) (*RollupCoreTransitionInitialized, error) {
	event := new(RollupCoreTransitionInitialized)
	if err := _RollupCoreTransition.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupCoreTransitionPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the RollupCoreTransition contract.
type RollupCoreTransitionPausedIterator struct {
	Event *RollupCoreTransitionPaused // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupCoreTransitionPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupCoreTransitionPaused)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupCoreTransitionPaused)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupCoreTransitionPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupCoreTransitionPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupCoreTransitionPaused represents a Paused event raised by the RollupCoreTransition contract.
type RollupCoreTransitionPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_RollupCoreTransition *RollupCoreTransitionFilterer) FilterPaused(opts *bind.FilterOpts) (*RollupCoreTransitionPausedIterator, error) {

	logs, sub, err := _RollupCoreTransition.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &RollupCoreTransitionPausedIterator{contract: _RollupCoreTransition.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_RollupCoreTransition *RollupCoreTransitionFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *RollupCoreTransitionPaused) (event.Subscription, error) {

	logs, sub, err := _RollupCoreTransition.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupCoreTransitionPaused)
				if err := _RollupCoreTransition.contract.UnpackLog(event, "Paused", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParsePaused is a log parse operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_RollupCoreTransition *RollupCoreTransitionFilterer) ParsePaused(log types.Log) (*RollupCoreTransitionPaused, error) {
	event := new(RollupCoreTransitionPaused)
	if err := _RollupCoreTransition.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupCoreTransitionRollupChallengeStartedIterator is returned from FilterRollupChallengeStarted and is used to iterate over the raw logs and unpacked data for RollupChallengeStarted events raised by the RollupCoreTransition contract.
type RollupCoreTransitionRollupChallengeStartedIterator struct {
	Event *RollupCoreTransitionRollupChallengeStarted // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupCoreTransitionRollupChallengeStartedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupCoreTransitionRollupChallengeStarted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupCoreTransitionRollupChallengeStarted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupCoreTransitionRollupChallengeStartedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupCoreTransitionRollupChallengeStartedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupCoreTransitionRollupChallengeStarted represents a RollupChallengeStarted event raised by the RollupCoreTransition contract.
type RollupCoreTransitionRollupChallengeStarted struct {
	ChallengeIndex      uint64
	Asserter            common.Address
	Challenger          common.Address
	ChallengedAssertion uint64
	Raw                 types.Log // Blockchain specific contextual infos
}

// FilterRollupChallengeStarted is a free log retrieval operation binding the contract event 0x6db7dc2f507647d135035469b27aa79cea90582779d084a7821d6cd092cbd873.
//
// Solidity: event RollupChallengeStarted(uint64 indexed challengeIndex, address asserter, address challenger, uint64 challengedAssertion)
func (_RollupCoreTransition *RollupCoreTransitionFilterer) FilterRollupChallengeStarted(opts *bind.FilterOpts, challengeIndex []uint64) (*RollupCoreTransitionRollupChallengeStartedIterator, error) {

	var challengeIndexRule []interface{}
	for _, challengeIndexItem := range challengeIndex {
		challengeIndexRule = append(challengeIndexRule, challengeIndexItem)
	}

	logs, sub, err := _RollupCoreTransition.contract.FilterLogs(opts, "RollupChallengeStarted", challengeIndexRule)
	if err != nil {
		return nil, err
	}
	return &RollupCoreTransitionRollupChallengeStartedIterator{contract: _RollupCoreTransition.contract, event: "RollupChallengeStarted", logs: logs, sub: sub}, nil
}

// WatchRollupChallengeStarted is a free log subscription operation binding the contract event 0x6db7dc2f507647d135035469b27aa79cea90582779d084a7821d6cd092cbd873.
//
// Solidity: event RollupChallengeStarted(uint64 indexed challengeIndex, address asserter, address challenger, uint64 challengedAssertion)
func (_RollupCoreTransition *RollupCoreTransitionFilterer) WatchRollupChallengeStarted(opts *bind.WatchOpts, sink chan<- *RollupCoreTransitionRollupChallengeStarted, challengeIndex []uint64) (event.Subscription, error) {

	var challengeIndexRule []interface{}
	for _, challengeIndexItem := range challengeIndex {
		challengeIndexRule = append(challengeIndexRule, challengeIndexItem)
	}

	logs, sub, err := _RollupCoreTransition.contract.WatchLogs(opts, "RollupChallengeStarted", challengeIndexRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupCoreTransitionRollupChallengeStarted)
				if err := _RollupCoreTransition.contract.UnpackLog(event, "RollupChallengeStarted", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRollupChallengeStarted is a log parse operation binding the contract event 0x6db7dc2f507647d135035469b27aa79cea90582779d084a7821d6cd092cbd873.
//
// Solidity: event RollupChallengeStarted(uint64 indexed challengeIndex, address asserter, address challenger, uint64 challengedAssertion)
func (_RollupCoreTransition *RollupCoreTransitionFilterer) ParseRollupChallengeStarted(log types.Log) (*RollupCoreTransitionRollupChallengeStarted, error) {
	event := new(RollupCoreTransitionRollupChallengeStarted)
	if err := _RollupCoreTransition.contract.UnpackLog(event, "RollupChallengeStarted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupCoreTransitionRollupInitializedIterator is returned from FilterRollupInitialized and is used to iterate over the raw logs and unpacked data for RollupInitialized events raised by the RollupCoreTransition contract.
type RollupCoreTransitionRollupInitializedIterator struct {
	Event *RollupCoreTransitionRollupInitialized // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupCoreTransitionRollupInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupCoreTransitionRollupInitialized)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupCoreTransitionRollupInitialized)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupCoreTransitionRollupInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupCoreTransitionRollupInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupCoreTransitionRollupInitialized represents a RollupInitialized event raised by the RollupCoreTransition contract.
type RollupCoreTransitionRollupInitialized struct {
	MachineHash [32]byte
	ChainId     *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterRollupInitialized is a free log retrieval operation binding the contract event 0xfc1b83c11d99d08a938e0b82a0bd45f822f71ff5abf23f999c93c4533d752464.
//
// Solidity: event RollupInitialized(bytes32 machineHash, uint256 chainId)
func (_RollupCoreTransition *RollupCoreTransitionFilterer) FilterRollupInitialized(opts *bind.FilterOpts) (*RollupCoreTransitionRollupInitializedIterator, error) {

	logs, sub, err := _RollupCoreTransition.contract.FilterLogs(opts, "RollupInitialized")
	if err != nil {
		return nil, err
	}
	return &RollupCoreTransitionRollupInitializedIterator{contract: _RollupCoreTransition.contract, event: "RollupInitialized", logs: logs, sub: sub}, nil
}

// WatchRollupInitialized is a free log subscription operation binding the contract event 0xfc1b83c11d99d08a938e0b82a0bd45f822f71ff5abf23f999c93c4533d752464.
//
// Solidity: event RollupInitialized(bytes32 machineHash, uint256 chainId)
func (_RollupCoreTransition *RollupCoreTransitionFilterer) WatchRollupInitialized(opts *bind.WatchOpts, sink chan<- *RollupCoreTransitionRollupInitialized) (event.Subscription, error) {

	logs, sub, err := _RollupCoreTransition.contract.WatchLogs(opts, "RollupInitialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupCoreTransitionRollupInitialized)
				if err := _RollupCoreTransition.contract.UnpackLog(event, "RollupInitialized", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRollupInitialized is a log parse operation binding the contract event 0xfc1b83c11d99d08a938e0b82a0bd45f822f71ff5abf23f999c93c4533d752464.
//
// Solidity: event RollupInitialized(bytes32 machineHash, uint256 chainId)
func (_RollupCoreTransition *RollupCoreTransitionFilterer) ParseRollupInitialized(log types.Log) (*RollupCoreTransitionRollupInitialized, error) {
	event := new(RollupCoreTransitionRollupInitialized)
	if err := _RollupCoreTransition.contract.UnpackLog(event, "RollupInitialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupCoreTransitionUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the RollupCoreTransition contract.
type RollupCoreTransitionUnpausedIterator struct {
	Event *RollupCoreTransitionUnpaused // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupCoreTransitionUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupCoreTransitionUnpaused)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupCoreTransitionUnpaused)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupCoreTransitionUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupCoreTransitionUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupCoreTransitionUnpaused represents a Unpaused event raised by the RollupCoreTransition contract.
type RollupCoreTransitionUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_RollupCoreTransition *RollupCoreTransitionFilterer) FilterUnpaused(opts *bind.FilterOpts) (*RollupCoreTransitionUnpausedIterator, error) {

	logs, sub, err := _RollupCoreTransition.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &RollupCoreTransitionUnpausedIterator{contract: _RollupCoreTransition.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_RollupCoreTransition *RollupCoreTransitionFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *RollupCoreTransitionUnpaused) (event.Subscription, error) {

	logs, sub, err := _RollupCoreTransition.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupCoreTransitionUnpaused)
				if err := _RollupCoreTransition.contract.UnpackLog(event, "Unpaused", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUnpaused is a log parse operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_RollupCoreTransition *RollupCoreTransitionFilterer) ParseUnpaused(log types.Log) (*RollupCoreTransitionUnpaused, error) {
	event := new(RollupCoreTransitionUnpaused)
	if err := _RollupCoreTransition.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupCoreTransitionUserStakeUpdatedIterator is returned from FilterUserStakeUpdated and is used to iterate over the raw logs and unpacked data for UserStakeUpdated events raised by the RollupCoreTransition contract.
type RollupCoreTransitionUserStakeUpdatedIterator struct {
	Event *RollupCoreTransitionUserStakeUpdated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupCoreTransitionUserStakeUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupCoreTransitionUserStakeUpdated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupCoreTransitionUserStakeUpdated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupCoreTransitionUserStakeUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupCoreTransitionUserStakeUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupCoreTransitionUserStakeUpdated represents a UserStakeUpdated event raised by the RollupCoreTransition contract.
type RollupCoreTransitionUserStakeUpdated struct {
	User              common.Address
	WithdrawalAddress common.Address
	InitialBalance    *big.Int
	FinalBalance      *big.Int
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterUserStakeUpdated is a free log retrieval operation binding the contract event 0xd957cf2340073335d256f72a9ef89cf1a43c31143341a6a53575ef33e987beb8.
//
// Solidity: event UserStakeUpdated(address indexed user, address indexed withdrawalAddress, uint256 initialBalance, uint256 finalBalance)
func (_RollupCoreTransition *RollupCoreTransitionFilterer) FilterUserStakeUpdated(opts *bind.FilterOpts, user []common.Address, withdrawalAddress []common.Address) (*RollupCoreTransitionUserStakeUpdatedIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}
	var withdrawalAddressRule []interface{}
	for _, withdrawalAddressItem := range withdrawalAddress {
		withdrawalAddressRule = append(withdrawalAddressRule, withdrawalAddressItem)
	}

	logs, sub, err := _RollupCoreTransition.contract.FilterLogs(opts, "UserStakeUpdated", userRule, withdrawalAddressRule)
	if err != nil {
		return nil, err
	}
	return &RollupCoreTransitionUserStakeUpdatedIterator{contract: _RollupCoreTransition.contract, event: "UserStakeUpdated", logs: logs, sub: sub}, nil
}

// WatchUserStakeUpdated is a free log subscription operation binding the contract event 0xd957cf2340073335d256f72a9ef89cf1a43c31143341a6a53575ef33e987beb8.
//
// Solidity: event UserStakeUpdated(address indexed user, address indexed withdrawalAddress, uint256 initialBalance, uint256 finalBalance)
func (_RollupCoreTransition *RollupCoreTransitionFilterer) WatchUserStakeUpdated(opts *bind.WatchOpts, sink chan<- *RollupCoreTransitionUserStakeUpdated, user []common.Address, withdrawalAddress []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}
	var withdrawalAddressRule []interface{}
	for _, withdrawalAddressItem := range withdrawalAddress {
		withdrawalAddressRule = append(withdrawalAddressRule, withdrawalAddressItem)
	}

	logs, sub, err := _RollupCoreTransition.contract.WatchLogs(opts, "UserStakeUpdated", userRule, withdrawalAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupCoreTransitionUserStakeUpdated)
				if err := _RollupCoreTransition.contract.UnpackLog(event, "UserStakeUpdated", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUserStakeUpdated is a log parse operation binding the contract event 0xd957cf2340073335d256f72a9ef89cf1a43c31143341a6a53575ef33e987beb8.
//
// Solidity: event UserStakeUpdated(address indexed user, address indexed withdrawalAddress, uint256 initialBalance, uint256 finalBalance)
func (_RollupCoreTransition *RollupCoreTransitionFilterer) ParseUserStakeUpdated(log types.Log) (*RollupCoreTransitionUserStakeUpdated, error) {
	event := new(RollupCoreTransitionUserStakeUpdated)
	if err := _RollupCoreTransition.contract.UnpackLog(event, "UserStakeUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupCoreTransitionUserWithdrawableFundsUpdatedIterator is returned from FilterUserWithdrawableFundsUpdated and is used to iterate over the raw logs and unpacked data for UserWithdrawableFundsUpdated events raised by the RollupCoreTransition contract.
type RollupCoreTransitionUserWithdrawableFundsUpdatedIterator struct {
	Event *RollupCoreTransitionUserWithdrawableFundsUpdated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupCoreTransitionUserWithdrawableFundsUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupCoreTransitionUserWithdrawableFundsUpdated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupCoreTransitionUserWithdrawableFundsUpdated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupCoreTransitionUserWithdrawableFundsUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupCoreTransitionUserWithdrawableFundsUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupCoreTransitionUserWithdrawableFundsUpdated represents a UserWithdrawableFundsUpdated event raised by the RollupCoreTransition contract.
type RollupCoreTransitionUserWithdrawableFundsUpdated struct {
	User           common.Address
	InitialBalance *big.Int
	FinalBalance   *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterUserWithdrawableFundsUpdated is a free log retrieval operation binding the contract event 0xa740af14c56e4e04a617b1de1eb20de73270decbaaead14f142aabf3038e5ae2.
//
// Solidity: event UserWithdrawableFundsUpdated(address indexed user, uint256 initialBalance, uint256 finalBalance)
func (_RollupCoreTransition *RollupCoreTransitionFilterer) FilterUserWithdrawableFundsUpdated(opts *bind.FilterOpts, user []common.Address) (*RollupCoreTransitionUserWithdrawableFundsUpdatedIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _RollupCoreTransition.contract.FilterLogs(opts, "UserWithdrawableFundsUpdated", userRule)
	if err != nil {
		return nil, err
	}
	return &RollupCoreTransitionUserWithdrawableFundsUpdatedIterator{contract: _RollupCoreTransition.contract, event: "UserWithdrawableFundsUpdated", logs: logs, sub: sub}, nil
}

// WatchUserWithdrawableFundsUpdated is a free log subscription operation binding the contract event 0xa740af14c56e4e04a617b1de1eb20de73270decbaaead14f142aabf3038e5ae2.
//
// Solidity: event UserWithdrawableFundsUpdated(address indexed user, uint256 initialBalance, uint256 finalBalance)
func (_RollupCoreTransition *RollupCoreTransitionFilterer) WatchUserWithdrawableFundsUpdated(opts *bind.WatchOpts, sink chan<- *RollupCoreTransitionUserWithdrawableFundsUpdated, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _RollupCoreTransition.contract.WatchLogs(opts, "UserWithdrawableFundsUpdated", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupCoreTransitionUserWithdrawableFundsUpdated)
				if err := _RollupCoreTransition.contract.UnpackLog(event, "UserWithdrawableFundsUpdated", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUserWithdrawableFundsUpdated is a log parse operation binding the contract event 0xa740af14c56e4e04a617b1de1eb20de73270decbaaead14f142aabf3038e5ae2.
//
// Solidity: event UserWithdrawableFundsUpdated(address indexed user, uint256 initialBalance, uint256 finalBalance)
func (_RollupCoreTransition *RollupCoreTransitionFilterer) ParseUserWithdrawableFundsUpdated(log types.Log) (*RollupCoreTransitionUserWithdrawableFundsUpdated, error) {
	event := new(RollupCoreTransitionUserWithdrawableFundsUpdated)
	if err := _RollupCoreTransition.contract.UnpackLog(event, "UserWithdrawableFundsUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupUserLogicTransitionalMetaData contains all meta data concerning the RollupUserLogicTransitional contract.
var RollupUserLogicTransitionalMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"previousAdmin\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"newAdmin\",\"type\":\"address\"}],\"name\":\"AdminChanged\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"blockHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"sendRoot\",\"type\":\"bytes32\"}],\"name\":\"AssertionConfirmed\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"parentAssertionHash\",\"type\":\"bytes32\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"prevPrevAssertionHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"sequencerBatchAcc\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"nextInboxPosition\",\"type\":\"uint64\"}],\"internalType\":\"structLegacyConfigData\",\"name\":\"configData\",\"type\":\"tuple\"}],\"internalType\":\"structLegacyBeforeStateData\",\"name\":\"beforeStateData\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"beforeState\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"afterState\",\"type\":\"tuple\"}],\"indexed\":false,\"internalType\":\"structLegacyAssertionInputs\",\"name\":\"assertion\",\"type\":\"tuple\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"afterInboxBatchAcc\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"targetParentChainBlockHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"}],\"name\":\"AssertionCreated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"parentAssertionHash\",\"type\":\"bytes32\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"prevPrevAssertionHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"sequencerBatchAcc\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"bytes32\",\"name\":\"targetParentChainBlockHash\",\"type\":\"bytes32\"}],\"internalType\":\"structConfigData\",\"name\":\"configData\",\"type\":\"tuple\"}],\"internalType\":\"structBeforeStateData\",\"name\":\"beforeStateData\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"beforeState\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"afterState\",\"type\":\"tuple\"}],\"indexed\":false,\"internalType\":\"structAssertionInputs\",\"name\":\"assertion\",\"type\":\"tuple\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"afterInboxBatchAcc\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"targetParentChainBlockHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"}],\"name\":\"AssertionCreated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"beacon\",\"type\":\"address\"}],\"name\":\"BeaconUpgraded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"uint8\",\"name\":\"version\",\"type\":\"uint8\"}],\"name\":\"Initialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Paused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"uint64\",\"name\":\"challengeIndex\",\"type\":\"uint64\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"asserter\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"challenger\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint64\",\"name\":\"challengedAssertion\",\"type\":\"uint64\"}],\"name\":\"RollupChallengeStarted\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"bytes32\",\"name\":\"machineHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"chainId\",\"type\":\"uint256\"}],\"name\":\"RollupInitialized\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":false,\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"Unpaused\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"implementation\",\"type\":\"address\"}],\"name\":\"Upgraded\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"implementation\",\"type\":\"address\"}],\"name\":\"UpgradedSecondary\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"address\",\"name\":\"withdrawalAddress\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"initialBalance\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"finalBalance\",\"type\":\"uint256\"}],\"name\":\"UserStakeUpdated\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"initialBalance\",\"type\":\"uint256\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"finalBalance\",\"type\":\"uint256\"}],\"name\":\"UserWithdrawableFundsUpdated\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"name\":\"_stakerMap\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"amountStaked\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"latestStakedAssertion\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"index\",\"type\":\"uint64\"},{\"internalType\":\"bool\",\"name\":\"isStaked\",\"type\":\"bool\"},{\"internalType\":\"address\",\"name\":\"withdrawalAddress\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"stakerAddress\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"expectedWithdrawalAddress\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"tokenAmount\",\"type\":\"uint256\"}],\"name\":\"addToDeposit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"staker\",\"type\":\"address\"}],\"name\":\"amountStaked\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"anyTrustFastConfirmer\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"baseStake\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"bridge\",\"outputs\":[{\"internalType\":\"contractIBridge\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"chainId\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"challengeGracePeriodBlocks\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"challengeManager\",\"outputs\":[{\"internalType\":\"contractIEdgeChallengeManager\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"prevAssertionHash\",\"type\":\"bytes32\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"state\",\"type\":\"tuple\"},{\"internalType\":\"bytes32\",\"name\":\"inboxAcc\",\"type\":\"bytes32\"}],\"name\":\"computeAssertionHash\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"prevAssertionHash\",\"type\":\"bytes32\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"confirmState\",\"type\":\"tuple\"},{\"internalType\":\"bytes32\",\"name\":\"winningEdgeId\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"nextInboxPosition\",\"type\":\"uint64\"}],\"internalType\":\"structLegacyConfigData\",\"name\":\"prevConfig\",\"type\":\"tuple\"},{\"internalType\":\"bytes32\",\"name\":\"inboxAcc\",\"type\":\"bytes32\"}],\"name\":\"confirmAssertion\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"prevAssertionHash\",\"type\":\"bytes32\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"confirmState\",\"type\":\"tuple\"},{\"internalType\":\"bytes32\",\"name\":\"winningEdgeId\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"bytes32\",\"name\":\"targetParentChainBlockHash\",\"type\":\"bytes32\"}],\"internalType\":\"structConfigData\",\"name\":\"prevConfig\",\"type\":\"tuple\"},{\"internalType\":\"bytes32\",\"name\":\"inboxAcc\",\"type\":\"bytes32\"}],\"name\":\"confirmAssertion\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"confirmPeriodBlocks\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"parentAssertionHash\",\"type\":\"bytes32\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"confirmState\",\"type\":\"tuple\"},{\"internalType\":\"bytes32\",\"name\":\"inboxAcc\",\"type\":\"bytes32\"}],\"name\":\"fastConfirmAssertion\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"prevPrevAssertionHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"sequencerBatchAcc\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"nextInboxPosition\",\"type\":\"uint64\"}],\"internalType\":\"structLegacyConfigData\",\"name\":\"configData\",\"type\":\"tuple\"}],\"internalType\":\"structLegacyBeforeStateData\",\"name\":\"beforeStateData\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"beforeState\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"afterState\",\"type\":\"tuple\"}],\"internalType\":\"structLegacyAssertionInputs\",\"name\":\"assertion\",\"type\":\"tuple\"},{\"internalType\":\"bytes32\",\"name\":\"expectedAssertionHash\",\"type\":\"bytes32\"}],\"name\":\"fastConfirmNewAssertion\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"prevPrevAssertionHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"sequencerBatchAcc\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"bytes32\",\"name\":\"targetParentChainBlockHash\",\"type\":\"bytes32\"}],\"internalType\":\"structConfigData\",\"name\":\"configData\",\"type\":\"tuple\"}],\"internalType\":\"structBeforeStateData\",\"name\":\"beforeStateData\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"beforeState\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"afterState\",\"type\":\"tuple\"}],\"internalType\":\"structAssertionInputs\",\"name\":\"assertion\",\"type\":\"tuple\"},{\"internalType\":\"bytes32\",\"name\":\"expectedAssertionHash\",\"type\":\"bytes32\"}],\"name\":\"fastConfirmNewAssertion\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"genesisAssertionHash\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"}],\"name\":\"getAssertion\",\"outputs\":[{\"components\":[{\"internalType\":\"uint64\",\"name\":\"firstChildBlock\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"secondChildBlock\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"createdAtBlock\",\"type\":\"uint64\"},{\"internalType\":\"bool\",\"name\":\"isFirstChild\",\"type\":\"bool\"},{\"internalType\":\"enumAssertionStatus\",\"name\":\"status\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"configHash\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionNode\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"}],\"name\":\"getAssertionCreationBlockForLogLookup\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"}],\"name\":\"getFirstChildCreationBlock\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"}],\"name\":\"getSecondChildCreationBlock\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"staker\",\"type\":\"address\"}],\"name\":\"getStaker\",\"outputs\":[{\"components\":[{\"internalType\":\"uint256\",\"name\":\"amountStaked\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"latestStakedAssertion\",\"type\":\"bytes32\"},{\"internalType\":\"uint64\",\"name\":\"index\",\"type\":\"uint64\"},{\"internalType\":\"bool\",\"name\":\"isStaked\",\"type\":\"bool\"},{\"internalType\":\"address\",\"name\":\"withdrawalAddress\",\"type\":\"address\"}],\"internalType\":\"structIRollupCore.Staker\",\"name\":\"\",\"type\":\"tuple\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint64\",\"name\":\"stakerNum\",\"type\":\"uint64\"}],\"name\":\"getStakerAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"getValidators\",\"outputs\":[{\"internalType\":\"address[]\",\"name\":\"\",\"type\":\"address[]\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"inbox\",\"outputs\":[{\"internalType\":\"contractIInboxBase\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_stakeToken\",\"type\":\"address\"}],\"name\":\"initialize\",\"outputs\":[],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"}],\"name\":\"isFirstChild\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"}],\"name\":\"isPending\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"staker\",\"type\":\"address\"}],\"name\":\"isStaked\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"validator\",\"type\":\"address\"}],\"name\":\"isValidator\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"latestConfirmed\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"staker\",\"type\":\"address\"}],\"name\":\"latestStakedAssertion\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"loserStakeEscrow\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"melConfig\",\"outputs\":[{\"internalType\":\"contractIMelConfig\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"minimumAssertionPeriod\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenAmount\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"_withdrawalAddress\",\"type\":\"address\"}],\"name\":\"newStake\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenAmount\",\"type\":\"uint256\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"prevPrevAssertionHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"sequencerBatchAcc\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"bytes32\",\"name\":\"targetParentChainBlockHash\",\"type\":\"bytes32\"}],\"internalType\":\"structConfigData\",\"name\":\"configData\",\"type\":\"tuple\"}],\"internalType\":\"structBeforeStateData\",\"name\":\"beforeStateData\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"beforeState\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"afterState\",\"type\":\"tuple\"}],\"internalType\":\"structAssertionInputs\",\"name\":\"assertion\",\"type\":\"tuple\"},{\"internalType\":\"bytes32\",\"name\":\"expectedAssertionHash\",\"type\":\"bytes32\"}],\"name\":\"newStakeOnNewAssertion\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenAmount\",\"type\":\"uint256\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"prevPrevAssertionHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"sequencerBatchAcc\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"bytes32\",\"name\":\"targetParentChainBlockHash\",\"type\":\"bytes32\"}],\"internalType\":\"structConfigData\",\"name\":\"configData\",\"type\":\"tuple\"}],\"internalType\":\"structBeforeStateData\",\"name\":\"beforeStateData\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"beforeState\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"afterState\",\"type\":\"tuple\"}],\"internalType\":\"structAssertionInputs\",\"name\":\"assertion\",\"type\":\"tuple\"},{\"internalType\":\"bytes32\",\"name\":\"expectedAssertionHash\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"_withdrawalAddress\",\"type\":\"address\"}],\"name\":\"newStakeOnNewAssertion\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenAmount\",\"type\":\"uint256\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"prevPrevAssertionHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"sequencerBatchAcc\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"nextInboxPosition\",\"type\":\"uint64\"}],\"internalType\":\"structLegacyConfigData\",\"name\":\"configData\",\"type\":\"tuple\"}],\"internalType\":\"structLegacyBeforeStateData\",\"name\":\"beforeStateData\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"beforeState\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"afterState\",\"type\":\"tuple\"}],\"internalType\":\"structLegacyAssertionInputs\",\"name\":\"assertion\",\"type\":\"tuple\"},{\"internalType\":\"bytes32\",\"name\":\"expectedAssertionHash\",\"type\":\"bytes32\"},{\"internalType\":\"address\",\"name\":\"_withdrawalAddress\",\"type\":\"address\"}],\"name\":\"newStakeOnNewAssertion\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"tokenAmount\",\"type\":\"uint256\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"prevPrevAssertionHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"sequencerBatchAcc\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"nextInboxPosition\",\"type\":\"uint64\"}],\"internalType\":\"structLegacyConfigData\",\"name\":\"configData\",\"type\":\"tuple\"}],\"internalType\":\"structLegacyBeforeStateData\",\"name\":\"beforeStateData\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"beforeState\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"afterState\",\"type\":\"tuple\"}],\"internalType\":\"structLegacyAssertionInputs\",\"name\":\"assertion\",\"type\":\"tuple\"},{\"internalType\":\"bytes32\",\"name\":\"expectedAssertionHash\",\"type\":\"bytes32\"}],\"name\":\"newStakeOnNewAssertion\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"outbox\",\"outputs\":[{\"internalType\":\"contractIOutbox\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"owner\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"paused\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"proxiableUUID\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"target\",\"type\":\"uint256\"}],\"name\":\"reduceDeposit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"removeWhitelistAfterFork\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"removeWhitelistAfterValidatorAfk\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"returnOldDeposit\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"stakerAddress\",\"type\":\"address\"}],\"name\":\"returnOldDepositFor\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rollupDeploymentBlock\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rollupEventInbox\",\"outputs\":[{\"internalType\":\"contractIRollupEventInbox\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"sequencerInbox\",\"outputs\":[{\"internalType\":\"contractISequencerInbox\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"prevPrevAssertionHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"sequencerBatchAcc\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"nextInboxPosition\",\"type\":\"uint64\"}],\"internalType\":\"structLegacyConfigData\",\"name\":\"configData\",\"type\":\"tuple\"}],\"internalType\":\"structLegacyBeforeStateData\",\"name\":\"beforeStateData\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"beforeState\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"afterState\",\"type\":\"tuple\"}],\"internalType\":\"structLegacyAssertionInputs\",\"name\":\"assertion\",\"type\":\"tuple\"},{\"internalType\":\"bytes32\",\"name\":\"expectedAssertionHash\",\"type\":\"bytes32\"}],\"name\":\"stakeOnNewAssertion\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"prevPrevAssertionHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"sequencerBatchAcc\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"bytes32\",\"name\":\"targetParentChainBlockHash\",\"type\":\"bytes32\"}],\"internalType\":\"structConfigData\",\"name\":\"configData\",\"type\":\"tuple\"}],\"internalType\":\"structBeforeStateData\",\"name\":\"beforeStateData\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"beforeState\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"afterState\",\"type\":\"tuple\"}],\"internalType\":\"structAssertionInputs\",\"name\":\"assertion\",\"type\":\"tuple\"},{\"internalType\":\"bytes32\",\"name\":\"expectedAssertionHash\",\"type\":\"bytes32\"}],\"name\":\"stakeOnNewAssertion\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"stakeToken\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"stakerCount\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"totalWithdrawableFunds\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"state\",\"type\":\"tuple\"},{\"internalType\":\"bytes32\",\"name\":\"prevAssertionHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"inboxAcc\",\"type\":\"bytes32\"}],\"name\":\"validateAssertionHash\",\"outputs\":[],\"stateMutability\":\"pure\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"uint64\",\"name\":\"nextInboxPosition\",\"type\":\"uint64\"}],\"internalType\":\"structLegacyConfigData\",\"name\":\"configData\",\"type\":\"tuple\"}],\"name\":\"validateConfig\",\"outputs\":[],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"assertionHash\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"bytes32\",\"name\":\"targetParentChainBlockHash\",\"type\":\"bytes32\"}],\"internalType\":\"structConfigData\",\"name\":\"configData\",\"type\":\"tuple\"}],\"name\":\"validateConfig\",\"outputs\":[],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"validatorAfkBlocks\",\"outputs\":[{\"internalType\":\"uint64\",\"name\":\"\",\"type\":\"uint64\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"validatorWalletCreator\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"validatorWhitelistDisabled\",\"outputs\":[{\"internalType\":\"bool\",\"name\":\"\",\"type\":\"bool\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"wasmModuleRoot\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"withdrawStakerFunds\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"user\",\"type\":\"address\"}],\"name\":\"withdrawableFunds\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"staker\",\"type\":\"address\"}],\"name\":\"withdrawalAddress\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x60e0604052620000196200003a60201b6200176c1760201c565b15156080523060a0524660c0523480156200003357600080fd5b5062000108565b60408051600481526024810182526020810180516001600160e01b03166302881c7960e11b1790529051600091829182916064916200007a9190620000d7565b600060405180830381855afa9150503d8060008114620000b7576040519150601f19603f3d011682016040523d82523d6000602084013e620000bc565b606091505b5091509150818015620000d0575080516020145b9250505090565b6000825160005b81811015620000fa5760208186018101518583015201620000de565b506000920191825250919050565b60805160a05160c0516148d56200015460003960006113f2015260008181610e150152818161145f01526114e4015260008181610a6a015281816133e5015261381601526148d56000f3fe608060405234801561001057600080fd5b50600436106103315760003560e01c806367d1ec09116101b5578063c2c2e68e116100f5578063c2c2e68e146107c1578063c4d66de8146107c9578063ce11e6ab146107dc578063d13666eb146107ef578063d855877814610802578063dff6978714610815578063e51019a61461081d578063e531d8c714610830578063e6b3082c14610843578063e78cea921461085d578063e8bd492214610870578063ee35f32714610904578063ef40a6701461090c578063f065de3f1461091f578063facd743b14610932578063fb0e722b14610945578063fe1902f51461095857600080fd5b806367d1ec09146105bc57806368129b14146105cf578063685f5ecc146105e25780636ddd3744146105f557806371ef232c146106085780637300201c1461061157806376e7e23b1461062457806384728cd01461062d57806388302884146106405780638da5cb5b146106605780638ee1a126146106685780639a8a059214610671578063a23c44b11461067a578063aa38a6e714610773578063b1b81e4a14610786578063b7ab4db514610799578063bc45e0ae146107ae57600080fd5b8063353325e011610280578063353325e0146104b65780633b86de19146104be5780633be680ea146104d157806345e38b64146104eb57806350f32f68146104f457806351ed6a301461050757806352d1902d1461051a57806355840a581461052257806356bbc9e61461053a57806357ef4ab91461054d578063588c7a16146105555780635c975abb146105685780636096686d1461057357806361373919146105865780636177fd181461058e5780636420fb9f146105a157806365f7f80d146105b457600080fd5b8063023a96fe1461033657806304972af9146103665780630c2477741461037b57806310b98a351461038e57806311715585146103a157806312ab3d3b146103cc57806313c56ca7146103e957806318baaab91461040a5780631b1689e9146104125780631b9d31cb1461041b5780631e83d30f1461042e5780632abdd230146104415780632e7acfa6146104545780632f30cabd14610467578063308362281461049057806333635fc2146104a3575b600080fd5b606954610349906001600160a01b031681565b6040516001600160a01b0390911681526020015b60405180910390f35b610379610374366004613d26565b61096b565b005b610379610389366004613d66565b610985565b61037961039c366004613db0565b610996565b6103b46103af366004613e0e565b610a4b565b6040516001600160401b03909116815260200161035d565b607b546103d99060ff1681565b604051901515815260200161035d565b6103fc6103f7366004613e0e565b610a66565b60405190815260200161035d565b610379610b9b565b6103fc607a5481565b610379610429366004613e3c565b610c15565b61037961043c366004613e0e565b610c5e565b6103fc61044f366004613e88565b610cae565b6066546103b4906001600160401b031681565b6103fc610475366004613e88565b6001600160a01b031660009081526078602052604090205490565b6103d961049e366004613e0e565b610ccc565b6103fc6104b1366004613ea5565b610ce8565b6103fc610d0d565b6103796104cc366004613edc565b610d49565b6069546103b490600160a01b90046001600160401b031681565b6103fc60715481565b610379610502366004613e3c565b610dce565b607054610349906001600160a01b031681565b6103fc610e08565b607b546103499061010090046001600160a01b031681565b6103b4610548366004613e0e565b610ecb565b610379610eed565b610379610563366004613e88565b610f36565b60335460ff166103d9565b610379610581366004613f09565b610fde565b6103fc611046565b6103d961059c366004613e88565b6110c0565b6103796105af366004613edc565b6110e8565b6074546103fc565b6103796105ca366004613edc565b6111a3565b6103796105dd366004613f49565b6111ed565b6103796105f0366004613f79565b611234565b610349610603366004613fcf565b611250565b6103fc60795481565b61037961061f366004613d66565b611289565b6103fc60675481565b61034961063b366004613e88565b611295565b61065361064e366004613e0e565b6112bd565b60405161035d9190614002565b61034961135e565b6103fc60685481565b6103fc60655481565b610722610688366004613e88565b6040805160a081018252600080825260208201819052918101829052606081018290526080810191909152506001600160a01b03908116600090815260776020908152604091829020825160a08101845281548152600182015492810192909252600201546001600160401b0381169282019290925260ff600160401b83041615156060820152600160481b909104909116608082015290565b60405161035d919081518152602080830151908201526040808301516001600160401b0316908201526060808301511515908201526080918201516001600160a01b03169181019190915260a00190565b606d54610349906001600160a01b031681565b610379610794366004613db0565b611368565b6107a16113c0565b60405161035d9190614069565b606e54610349906001600160a01b031681565b6103796113cc565b6103796107d7366004613e88565b611455565b606c54610349906001600160a01b031681565b6103796107fd366004613d26565b6115c8565b610379610810366004613edc565b6115de565b6076546103b4565b61037961082b3660046140b6565b611646565b6103d961083e366004613e0e565b6116a6565b6066546103b490600160401b90046001600160401b031681565b606b54610349906001600160a01b031681565b6108c561087e366004613e88565b6077602052600090815260409020805460018201546002909201549091906001600160401b03811690600160401b810460ff1690600160481b90046001600160a01b031685565b6040805195865260208601949094526001600160401b039092169284019290925290151560608301526001600160a01b0316608082015260a00161035d565b6103496116d6565b6103fc61091a366004613e88565b611744565b606f54610349906001600160a01b031681565b6103d9610940366004613e88565b61175f565b606a54610349906001600160a01b031681565b607d54610349906001600160a01b031681565b6109818161097884611804565b60010154611863565b5050565b61099183838333610c15565b505050565b336109a26072826118e7565b806109af5750607b5460ff165b6109d45760405162461bcd60e51b81526004016109cb906140f4565b60405180910390fd5b6109dc611908565b60006109e787611804565b90506109f7848260010154611863565b610a4188888888610a0e60808a0160608b01613fcf565b6001600160401b0316610a2760608b0160408c01613e88565b8754600160401b90046001600160401b031615158a611950565b5050505050505050565b6000610a5682611804565b546001600160401b031692915050565b60007f000000000000000000000000000000000000000000000000000000000000000015610adf576000828152607c602052604090205480610ad95760405162461bcd60e51b815260206004820152600c60248201526b2727afa0a9a9a2a92a24a7a760a11b60448201526064016109cb565b92915050565b6000610aea83611804565b6040805160c08101825282546001600160401b038082168352600160401b820481166020840152600160801b8204169282019290925260ff600160c01b8304811615156060830152929350610b7f92909184916080840191600160c81b9004166002811115610b5b57610b5b613fec565b6002811115610b6c57610b6c613fec565b8152602001600182015481525050611c0f565b54600160801b90046001600160401b031692915050565b919050565b607b5460ff1615610bbe5760405162461bcd60e51b81526004016109cb9061411b565b610bc6611c6a565b610c065760405162461bcd60e51b815260206004820152601160248201527056414c494441544f525f4e4f545f41464b60781b60448201526064016109cb565b607b805460ff19166001179055565b6001600160a01b038116610c3b5760405162461bcd60e51b81526004016109cb90614147565b610c458482611d98565b610c4f83836115de565b610c5884611e27565b50505050565b33610c6a6072826118e7565b80610c775750607b5460ff165b610c935760405162461bcd60e51b81526004016109cb906140f4565b610c9b611908565b610ca433611e3f565b6109913383611edd565b6001600160a01b031660009081526077602052604090206001015490565b6000610cd782611804565b54600160c01b900460ff1692915050565b6000610d0384610cfd368690038601866142fb565b84611fb9565b90505b9392505050565b6000610d17613c95565b604080516060810182528281526001602082015260009181018290529080610d40818481611fb9565b94505050505090565b33610d556072826118e7565b80610d625750607b5460ff165b610d7e5760405162461bcd60e51b81526004016109cb906140f4565b610d86611908565b6000610da160e0850185356020870135606088013587611ffd565b9050600080610db186848761223c565b9092509050610dc68284606089013584612439565b505050505050565b6001600160a01b038116610df45760405162461bcd60e51b81526004016109cb90614147565b610dfe8482611d98565b610c4f8383610d49565b6000306001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001614610ea65760405162461bcd60e51b815260206004820152603b60248201527f555550534e6f745570677261646561626c653a206d757374206e6f742062652060448201527a18d85b1b1959081d1a1c9bdd59da0819195b1959d85d1958d85b1b602a1b60648201526084016109cb565b507f2b1dbce74324248c222f0ec2d5ed7bd323cfc425b336f0253c5ccfda7265546d90565b6000610ed682611804565b54600160401b90046001600160401b031692915050565b33610ef96072826118e7565b80610f065750607b5460ff165b610f225760405162461bcd60e51b81526004016109cb906140f4565b610f2a611908565b610f33336124f1565b50565b80610f426072826118e7565b80610f4f5750607b5460ff165b610f6b5760405162461bcd60e51b81526004016109cb906140f4565b610f73611908565b610f7c82611295565b6001600160a01b0316336001600160a01b031614610fd55760405162461bcd60e51b81526020600482015260166024820152754e4f545f5749544844524157414c5f4144445245535360501b60448201526064016109cb565b610981826124f1565b610fe6611908565b607b5461010090046001600160a01b0316331461103a5760405162461bcd60e51b81526020600482015260126024820152712727aa2fa320a9aa2fa1a7a72324a926a2a960711b60448201526064016109cb565b610c5884848484612503565b6000611050611908565b600061105b336126ad565b9050600081116110a45760405162461bcd60e51b81526020600482015260146024820152734e4f5f46554e44535f544f5f574954484452415760601b60448201526064016109cb565b6070546110bb906001600160a01b0316338361272e565b905090565b6001600160a01b0316600090815260776020526040902060020154600160401b900460ff1690565b6110f0611908565b60008061110760e085018535602087013586612791565b9092509050600082600281111561112057611120613fec565b0361117057600061113285838661223c565b50905061113e81611804565b54600160c01b900460ff1661116e57606f5460705461116e916001600160a01b039182169116606088013561272e565b505b610c5861118e6111893687900387016101a08801614361565b612821565b6001600160401b03168483876101a001612836565b6111ab611908565b6000806111c260e085018535602087013586612791565b909250905060008260028111156111db576111db613fec565b036111705760006111328583866128d9565b6111f5611908565b6001600160a01b03811661121b5760405162461bcd60e51b81526004016109cb90614147565b6112258282611d98565b81156109815761098182611e27565b61123c611908565b611247838383612981565b61099181611e27565b60006076826001600160401b03168154811061126e5761126e61437d565b6000918252602090912001546001600160a01b031692915050565b61099183838333610dce565b6001600160a01b03908116600090815260776020526040902060020154600160481b90041690565b6112c5613cba565b6112ce82611804565b6040805160c08101825282546001600160401b038082168352600160401b820481166020840152600160801b8204169282019290925260ff600160c01b83048116151560608301529092916080840191600160c81b90910416600281111561133857611338613fec565b600281111561134957611349613fec565b81526020016001820154815250509050919050565b60006110bb612a51565b336113746072826118e7565b806113815750607b5460ff165b61139d5760405162461bcd60e51b81526004016109cb906140f4565b6113a5611908565b60006113b087611804565b90506109f7848260010154612a84565b60606110bb6072612ab8565b607b5460ff16156113ef5760405162461bcd60e51b81526004016109cb9061411b565b467f000000000000000000000000000000000000000000000000000000000000000003610c065760405162461bcd60e51b815260206004820152601460248201527310d210525397d25117d393d517d0d2105391d15160621b60448201526064016109cb565b6001600160a01b037f00000000000000000000000000000000000000000000000000000000000000001630036114e25760405162461bcd60e51b815260206004820152602c60248201527f46756e6374696f6e206d7573742062652063616c6c6564207468726f7567682060448201526b19195b1959d85d1958d85b1b60a21b60648201526084016109cb565b7f00000000000000000000000000000000000000000000000000000000000000006001600160a01b0316611514612ac5565b6001600160a01b03161461157f5760405162461bcd60e51b815260206004820152602c60248201527f46756e6374696f6e206d7573742062652063616c6c6564207468726f7567682060448201526b6163746976652070726f787960a01b60648201526084016109cb565b6001600160a01b038116610f335760405162461bcd60e51b815260206004820152601060248201526f2722a2a22fa9aa20a5a2afaa27a5a2a760811b60448201526064016109cb565b610981816115d584611804565b60010154612a84565b336115ea6072826118e7565b806115f75750607b5460ff165b6116135760405162461bcd60e51b81526004016109cb906140f4565b61161b611908565b600061163660e0850185356020870135606088013587611ffd565b9050600080610db18684876128d9565b61165f82611659368690038601866142fb565b83611fb9565b8414610c585760405162461bcd60e51b81526020600482015260166024820152750929cac82989288be82a6a68aa4a8929e9cbe9082a6960531b60448201526064016109cb565b600060016116b383611804565b54600160c81b900460ff1660028111156116cf576116cf613fec565b1492915050565b606b546040805163ee35f32760e01b815290516000926001600160a01b03169163ee35f3279160048083019260209291908290030181865afa158015611720573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906110bb919061439e565b6001600160a01b031660009081526077602052604090205490565b6000610ad96072836118e7565b60408051600481526024810182526020810180516001600160e01b03166302881c7960e11b1790529051600091829182916064916117aa91906143df565b600060405180830381855afa9150503d80600081146117e5576040519150601f19603f3d011682016040523d82523d6000602084013e6117ea565b606091505b50915091508180156117fd575080516020145b9250505090565b6000816118515760405162461bcd60e51b815260206004820152601b60248201527a415353455254494f4e5f49445f43414e4e4f545f42455f5a45524f60281b60448201526064016109cb565b50600090815260756020526040902090565b6118a28235602084013561187d6060860160408701613e88565b61188d6080870160608801613fcf565b61189d60a0880160808901613fcf565b612aed565b81146109815760405162461bcd60e51b81526020600482015260146024820152730869e9c8c928ebe9082a690be9a92a69a82a886960631b60448201526064016109cb565b6001600160a01b031660009081526001919091016020526040902054151590565b60335460ff161561194e5760405162461bcd60e51b815260206004820152601060248201526f14185d5cd8589b194e881c185d5cd95960821b60448201526064016109cb565b565b600061195b89611804565b805490915061197b908690600160801b90046001600160401b0316614411565b4310156119bc5760405162461bcd60e51b815260206004820152600f60248201526e4245464f52455f444541444c494e4560881b60448201526064016109cb565b6074548814611a095760405162461bcd60e51b81526020600482015260196024820152781414915597d393d517d310551154d517d0d3d3919254935151603a1b60448201526064016109cb565b8215611bf857604051637ed1449760e11b8152600481018790526000906001600160a01b0386169063fda2892e906024016101e060405180830381865afa158015611a58573d6000803e3d6000fd5b505050506040513d601f19601f82011682018060405250810190611a7c919061445f565b9050898160e0015114611abe5760405162461bcd60e51b815260206004820152600a6024820152692727aa2faba4a72722a960b11b60448201526064016109cb565b60018161016001516001811115611ad757611ad7613fec565b14611b195760405162461bcd60e51b8152602060048201526012602482015271115111d157d393d517d0d3d391925493515160721b60448201526064016109cb565b8061014001516001600160401b0316600003611b715760405162461bcd60e51b81526020600482015260176024820152765a45524f5f434f4e4649524d45445f41545f424c4f434b60481b60448201526064016109cb565b606954610140820151611b9491600160a01b90046001600160401b031690614549565b6001600160401b0316431015611bf65760405162461bcd60e51b815260206004820152602160248201527f4348414c4c454e47455f47524143455f504552494f445f4e4f545f50415353456044820152601160fa1b60648201526084016109cb565b505b611c0489898985612503565b505050505050505050565b600081608001516002811115611c2757611c27613fec565b03610f335760405162461bcd60e51b81526020600482015260136024820152721054d4d154951253d397d393d517d1561254d5606a1b60448201526064016109cb565b600080611c7e611c7960745490565b611804565b6040805160c08101825282546001600160401b038082168352600160401b820481166020840152600160801b8204169282019290925260ff600160c01b83048116151560608301529092916080840191600160c81b909104166002811115611ce857611ce8613fec565b6002811115611cf957611cf9613fec565b815260019190910154602090910152606654909150600160401b90046001600160401b03166000819003611d305760009250505090565b81604001516001600160401b0316600003611d4e5760009250505090565b81516001600160401b031615611d7e5781514390611d769083906001600160401b0316614411565b109250505090565b438183604001516001600160401b0316611d769190614411565b33611da46072826118e7565b80611db15750607b5460ff165b611dcd5760405162461bcd60e51b81526004016109cb906140f4565b611dd5611908565b611dde336110c0565b15611e1c5760405162461bcd60e51b815260206004820152600e60248201526d1053149150511657d4d51052d15160921b60448201526064016109cb565b610991338484612b59565b607054610f33906001600160a01b0316333084612c77565b611e48816110c0565b611e645760405162461bcd60e51b81526004016109cb90614569565b6000611e6f82610cae565b90506000611e7c60745490565b82149050600080611e8c84611804565b546001600160401b03161190508180611ea25750805b610c585760405162461bcd60e51b815260206004820152600c60248201526b5354414b455f41435449564560a01b60448201526064016109cb565b6001600160a01b0380831660009081526077602052604081206002810154815492939192600160481b9091049091169080851115611f505760405162461bcd60e51b815260206004820152601060248201526f544f4f5f4c4954544c455f5354414b4560801b60448201526064016109cb565b6000611f5c868361458d565b8685559050611f6b8382612caf565b826001600160a01b0316876001600160a01b03166000805160206148a98339815191528489604051611fa7929190918252602082015260400190565b60405180910390a39695505050505050565b6000610d0384611fc885612d54565b604080516020808201949094528082019290925260608083018790528151808403909101815260809092019052805191012090565b60008115806120305750600061201283611804565b54600160c81b900460ff16600281111561202e5761202e613fec565b145b6120765760405162461bcd60e51b815260206004820152601760248201527622ac2822a1aa22a22fa0a9a9a2a92a24a7a72fa9a2a2a760491b60448201526064016109cb565b61207f336110c0565b61209b5760405162461bcd60e51b81526004016109cb90614569565b826120a533611744565b10156120e85760405162461bcd60e51b8152602060048201526012602482015271494e53554646494349454e545f5354414b4560701b60448201526064016109cb565b82606754101561212a5760405162461bcd60e51b815260206004820152600d60248201526c5354414b455f544f4f5f4c4f5760981b60448201526064016109cb565b60006121458661213f368a90038a018a6142fb565b87611fb9565b90506121bd61215382611804565b6040805160c08101825282546001600160401b038082168352600160401b820481166020840152600160801b8204169282019290925260ff600160c01b83048116151560608301529092916080840191600160c81b909104166002811115610b5b57610b5b613fec565b60006121c833610cae565b9050818114806121ea575060006121de82611804565b546001600160401b0316115b6122315760405162461bcd60e51b81526020600482015260186024820152770a6a882968a88be9e9cbe829c9ea8908aa4be84a4829c86960431b60448201526064016109cb565b509695505050505050565b60008061224f6040860161097886611804565b600061227861226460e0880160c08901613fcf565b6101a08801906001600160401b0316612d84565b905060008113156122bb5760405162461bcd60e51b815260206004820152600d60248201526c24a72127ac2faa27a7afa320a960991b60448201526064016109cb565b606b60009054906101000a90046001600160a01b03166001600160a01b03166284120c6040518163ffffffff1660e01b8152600401602060405180830381865afa15801561230d573d6000803e3d6000fd5b505050506040513d601f19601f8201168201806040525081019061233191906145a0565b61234160e0880160c08901613fcf565b6001600160401b0316111561238e5760405162461bcd60e51b815260206004820152601360248201527212539093d617d393d517d413d4155310551151606a1b60448201526064016109cb565b6000806123ab60e089016101a08a01898b3560208d01358b612e15565b8094508195508297508398505050505086857fb59d3830618879267e8336eefb56e7a24ea84e444d5472721e556ee7ec6729ec8a8585606854606754606960009054906101000a90046001600160a01b0316606660009054906101000a90046001600160401b03166040516124269796959493929190614637565b60405180910390a3505050935093915050565b336000908152607760205260409020600101849055806124bc57600061245e84611804565b5461247990600160801b90046001600160401b03164361458d565b90506071548110156124ba5760405162461bcd60e51b815260206004820152600a60248201526954494d455f44454c544160b01b60448201526064016109cb565b505b6124c584611804565b54600160c01b900460ff16610c5857606f54607054610c58916001600160a01b0391821691168461272e565b6124fa81611e3f565b610f338161348b565b600061250e85611804565b905060018154600160c81b900460ff16600281111561252f5761252f613fec565b1461256a5760405162461bcd60e51b815260206004820152600b60248201526a4e4f545f50454e44494e4760a81b60448201526064016109cb565b61257d84610cfd368690038601866142fb565b85146125ba5760405162461bcd60e51b815260206004820152600c60248201526b434f4e4649524d5f4441544160a01b60448201526064016109cb565b60006125d36125ce36869003860186614361565b6134fe565b905060006125ee6125e936879003870187614361565b613509565b606c54604051630502677360e51b815260048101839052602481018590529192506001600160a01b03169063a04cee6090604401600060405180830381600087803b15801561263c57600080fd5b505af1158015612650573d6000803e3d6000fd5b505050607488905550825460ff60c81b1916600160c91b1783556040805183815260208101839052815189927ffc42829b29c259a7370ab56c8f69fce23b5f351a9ce151da453281993ec0090c928290030190a250505050505050565b6001600160a01b03811660009081526078602052604081208054908290556079805482919084906126df90849061458d565b909155505060408051828152600060208201526001600160a01b038516917fa740af14c56e4e04a617b1de1eb20de73270decbaaead14f142aabf3038e5ae2910160405180910390a292915050565b6040516001600160a01b03831660248201526044810182905261099190849063a9059cbb60e01b906064015b60408051601f198184030181529190526020810180516001600160e01b03166001600160e01b031990931692909217909152613515565b600080826127db5760405162461bcd60e51b815260206004820152601760248201527608ab0a08a86a88a88be82a6a68aa4a8929e9cbe9082a69604b1b60448201526064016109cb565b6127e483611804565b54600160c81b900460ff16915061280a85612804368990038901896142fb565b86611fb9565b905061281861215382611804565b94509492505050565b6020810151600090815b602002015192915050565b600084600003612848575060006128c6565b606b546001600160a01b03166316bf557961286460018861458d565b6040518263ffffffff1660e01b815260040161288291815260200190565b602060405180830381865afa15801561289f573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906128c391906145a0565b90505b6128d284848484610fde565b5050505050565b6000806128ec604086016115d586611804565b60008061290960e088016101a08901888a3560208c01358a612e15565b606854606754606954606654604051979b509599509397509195508a9489947f696f7b9b169d9a1fff13668d9a4797e1db36c4adbb654ae44068c489081ecf2d9461296f948f948b948b9491936001600160a01b0316916001600160401b031690614721565b60405180910390a35050935093915050565b8261298d6072826118e7565b8061299a5750607b5460ff165b6129b65760405162461bcd60e51b81526004016109cb906140f4565b6129be611908565b6129c7846110c0565b6129e35760405162461bcd60e51b81526004016109cb90614569565b826001600160a01b03166129f685611295565b6001600160a01b031614612a475760405162461bcd60e51b815260206004820152601860248201527757524f4e475f5749544844524157414c5f4144445245535360401b60448201526064016109cb565b610c5884836135e7565b60007fb53127684a568b3173ae13b9f8a6016e243e63b6e8ee1178d6a717850b5d61035b546001600160a01b0316919050565b6118a282356020840135612a9e6060860160408701613e88565b612aae6080870160608801613fcf565b866080013561365d565b60606000610d06836136a7565b60007f2b1dbce74324248c222f0ec2d5ed7bd323cfc425b336f0253c5ccfda7265546d612a75565b6040805160208101879052908101859052606084811b6001600160601b0319169082015260c083811b6001600160c01b031990811660748401529083901b16607c8201526000906084015b60405160208183030381529060405280519060200120905095945050505050565b6076805460018082019092557fb5732705f5241370a28908c2fe1303cb223f03b90d857fd0573f003f79fefed4810180546001600160a01b0319166001600160a01b038781169182179092556040805160a08101825287815260745460208083019182526001600160401b03808816848601908152606085018a81528b89166080870181815260008a8152607787528981209851895596519c88019c909c5591516002909601805491519b51969093166001600160481b031990911617600160401b9a15159a909a0299909917600160481b600160e81b031916600160481b949097169390930295909517909155815190815292830187905292939290916000805160206148a983398151915291015b60405180910390a350505050565b6040516001600160a01b0380851660248301528316604482015260648101829052610c589085906323b872dd60e01b9060840161275a565b6001600160a01b03821660009081526078602052604081205490612cd38383614411565b6001600160a01b0385166000908152607860205260408120829055607980549293508592909190612d05908490614411565b909155505060408051838152602081018390526001600160a01b038616917fa740af14c56e4e04a617b1de1eb20de73270decbaaead14f142aabf3038e5ae2910160405180910390a250505050565b600081604051602001612d6791906147a0565b604051602081830303815290604052805190602001209050919050565b600080612d9961118936869003860186614361565b905082816001600160401b03161015612db757600019915050610ad9565b82816001600160401b03161115612dd2576001915050610ad9565b6000612deb612de636879003870187614361565b613703565b6001600160401b03161115612e04576001915050610ad9565b6000915050610ad9565b5092915050565b60008080806004612e2c60a08b0160808c01614829565b6004811115612e3d57612e3d613fec565b1480612e6957506001612e5660a08b0160808c01614829565b6004811115612e6757612e67613fec565b145b80612e9457506002612e8160a08b0160808c01614829565b6004811115612e9257612e92613fec565b145b612ed35760405162461bcd60e51b815260206004820152601060248201526f4241445f41465445525f53544154555360801b60448201526064016109cb565b87612eed88612ee7368e90038e018e6142fb565b89611fb9565b14612f315760405162461bcd60e51b8152602060048201526014602482015273494e56414c49445f4245464f52455f535441544560601b60448201526064016109cb565b6004612f4360a08c0160808d01614829565b6004811115612f5457612f54613fec565b1480612f8057506001612f6d60a08c0160808d01614829565b6004811115612f7e57612f7e613fec565b145b612fbe5760405162461bcd60e51b815260206004820152600f60248201526e4241445f505245565f53544154555360881b60448201526064016109cb565b6000612fc989611804565b9050898b6000612fd98383613712565b12156130195760405162461bcd60e51b815260206004820152600f60248201526e494e424f585f4241434b574152445360881b60448201526064016109cb565b600461302b60a08e0160808f01614829565b600481111561303c5761303c613fec565b03613094576001955060006130518383613712565b136130945760405162461bcd60e51b815260206004820152601360248201527213d59154919313d5d7d4d510539114d5125313606a1b60448201526064016109cb565b606b54604080516221048360e21b815290516000926001600160a01b0316916284120c9160048083019260209291908290030181865afa1580156130dc573d6000803e3d6000fd5b505050506040513d601f19601f8201168201806040525081019061310091906145a0565b9050600061310e8483612d84565b131561314d5760405162461bcd60e51b815260206004820152600e60248201526d12539093d617d41054d517d1539160921b60448201526064016109cb565b600061316161118936869003860186614361565b6001600160401b031690508060000361317d57600096506131fb565b606b546001600160a01b03166316bf557961319960018461458d565b6040518263ffffffff1660e01b81526004016131b791815260200190565b602060405180830381865afa1580156131d4573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906131f891906145a0565b96505b5050505061321a898b80360381019061321491906142fb565b85611fb9565b945085851480613228575085155b6132705760405162461bcd60e51b81526020600482015260196024820152780aa9c8ab0a08a86a88a88be82a6a68aa4a8929e9cbe9082a69603b1b60448201526064016109cb565b600061327b86611804565b54600160c81b900460ff16600281111561329757613297613fec565b146132d55760405162461bcd60e51b815260206004820152600e60248201526d20a9a9a2a92a24a7a72fa9a2a2a760911b60448201526064016109cb565b6132dd613812565b8154606854606754606954606654949650600094613322946001600160401b03908116159461331d94909390926001600160a01b0390911691168961365d565b613933565b905061332d8261396a565b60008681526075602090815260409182902083518154928501519385015160608601511515600160c01b0260ff60c01b196001600160401b03928316600160801b0216600160801b600160c81b0319968316600160401b026001600160801b03199096169290931691909117939093179390931692909217178082556080830151839291829060ff60c81b1916600160c81b8360028111156133d1576133d1613fec565b021790555060a082015181600101559050507f00000000000000000000000000000000000000000000000000000000000000001561347c5760646001600160a01b031663a3b1b31d6040518163ffffffff1660e01b8152600401602060405180830381865afa158015613448573d6000803e3d6000fd5b505050506040513d601f19601f8201168201806040525081019061346c91906145a0565b6000878152607c60205260409020555b50509650965096509692505050565b6001600160a01b038082166000908152607760205260409020600281015481549192600160481b90910416906134c18282612caf565b6134ca846139d5565b60408051828152600060208201526001600160a01b0380851692908716916000805160206148a98339815191529101612c69565b80516000908161282b565b8051600090600161282b565b600061356a826040518060400160405280602081526020017f5361666545524332303a206c6f772d6c6576656c2063616c6c206661696c6564815250856001600160a01b0316613b819092919063ffffffff16565b80519091501561099157808060200190518101906135889190614844565b6109915760405162461bcd60e51b815260206004820152602a60248201527f5361666545524332303a204552433230206f7065726174696f6e20646964206e6044820152691bdd081cdd58d8d9595960b21b60648201526084016109cb565b6001600160a01b03821660009081526077602052604081208054909161360d8483614411565b808455600284015460408051858152602081018490529293506001600160a01b03600160481b909204821692918816916000805160206148a9833981519152910160405180910390a35050505050565b6040805160208101879052908101859052606084811b6001600160601b0319169082015260c083901b6001600160c01b0319166074820152607c8101829052600090609c01612b38565b6060816000018054806020026020016040519081016040528092919081815260200182805480156136f757602002820191906000526020600020905b8154815260200190600101908083116136e3575b50505050509050919050565b6020810151600090600161282b565b60008061372761118936869003860186614361565b9050600061373d61118936869003860186614361565b9050806001600160401b0316826001600160401b031610156137655760001992505050610ad9565b806001600160401b0316826001600160401b0316111561378a57600192505050610ad9565b600061379e612de636889003880188614361565b905060006137b4612de636889003880188614361565b9050806001600160401b0316826001600160401b031610156137de57600019945050505050610ad9565b806001600160401b0316826001600160401b03161115613805576001945050505050610ad9565b6000945050505050610ad9565b60007f00000000000000000000000000000000000000000000000000000000000000001561392257600060649050806001600160a01b0316632b407a826001836001600160a01b031663a3b1b31d6040518163ffffffff1660e01b8152600401602060405180830381865afa15801561388f573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906138b391906145a0565b6138bd919061458d565b6040518263ffffffff1660e01b81526004016138db91815260200190565b602060405180830381865afa1580156138f8573d6000803e3d6000fd5b505050506040513d601f19601f8201168201806040525081019061391c91906145a0565b91505090565b61392d60014361458d565b40905090565b61393b613cba565b613943613cba565b6001600160401b034316604082015292151560608401525060a08201526001608082015290565b80546001600160401b03166000036139975780546001600160401b031916436001600160401b0316179055565b8054600160401b90046001600160401b0316600003610f3357805467ffffffffffffffff60401b1916600160401b436001600160401b031602179055565b6001600160a01b03811660009081526077602052604090206002810154600160401b900460ff16613a185760405162461bcd60e51b81526004016109cb90614569565b6002810154607680546001600160401b0390921691613a399060019061458d565b81548110613a4957613a4961437d565b600091825260209091200154607680546001600160a01b03909216916001600160401b038416908110613a7e57613a7e61437d565b9060005260206000200160006101000a8154816001600160a01b0302191690836001600160a01b0316021790555080607760006076846001600160401b031681548110613acd57613acd61437d565b6000918252602080832091909101546001600160a01b03168352820192909252604001902060020180546001600160401b0319166001600160401b03929092169190911790556076805480613b2457613b2461485f565b60008281526020808220830160001990810180546001600160a01b03191690559092019092556001600160a01b039490941681526077909352505060408120818155600181019190915560020180546001600160e81b0319169055565b6060610d038484600085856001600160a01b0385163b613be35760405162461bcd60e51b815260206004820152601d60248201527f416464726573733a2063616c6c20746f206e6f6e2d636f6e747261637400000060448201526064016109cb565b600080866001600160a01b03168587604051613bff91906143df565b60006040518083038185875af1925050503d8060008114613c3c576040519150601f19603f3d011682016040523d82523d6000602084013e613c41565b606091505b5091509150613c51828286613c5c565b979650505050505050565b60608315613c6b575081610d06565b825115613c7b5782518084602001fd5b8160405162461bcd60e51b81526004016109cb9190614875565b6040518060400160405280613ca8613cf0565b8152602001613cb5613cf0565b905290565b6040805160c081018252600080825260208201819052918101829052606081018290529060808201908152600060209091015290565b60405180604001604052806002906020820280368337509192915050565b600060a08284031215613d2057600080fd5b50919050565b60008060c08385031215613d3957600080fd5b82359150613d4a8460208501613d0e565b90509250929050565b60006102608284031215613d2057600080fd5b60008060006102a08486031215613d7c57600080fd5b83359250613d8d8560208601613d53565b915061028084013590509250925092565b600060c08284031215613d2057600080fd5b6000806000806000806101e08789031215613dca57600080fd5b8635955060208701359450613de28860408901613d9e565b93506101008701359250613dfa886101208901613d0e565b91506101c087013590509295509295509295565b600060208284031215613e2057600080fd5b5035919050565b6001600160a01b0381168114610f3357600080fd5b6000806000806102c08587031215613e5357600080fd5b84359350613e648660208701613d53565b925061028085013591506102a0850135613e7d81613e27565b939692955090935050565b600060208284031215613e9a57600080fd5b8135610d0681613e27565b60008060006101008486031215613ebb57600080fd5b83359250613ecc8560208601613d9e565b915060e084013590509250925092565b6000806102808385031215613ef057600080fd5b613efa8484613d53565b94610260939093013593505050565b6000806000806101208587031215613f2057600080fd5b8435935060208501359250613f388660408701613d9e565b939692955092936101000135925050565b60008060408385031215613f5c57600080fd5b823591506020830135613f6e81613e27565b809150509250929050565b600080600060608486031215613f8e57600080fd5b8335613f9981613e27565b92506020840135613fa981613e27565b929592945050506040919091013590565b6001600160401b0381168114610f3357600080fd5b600060208284031215613fe157600080fd5b8135610d0681613fba565b634e487b7160e01b600052602160045260246000fd5b600060c0820190506001600160401b038084511683528060208501511660208401528060408501511660408401525060608301511515606083015260808301516003811061405257614052613fec565b8060808401525060a083015160a083015292915050565b6020808252825182820181905260009190848201906040850190845b818110156140aa5783516001600160a01b031683529284019291840191600101614085565b50909695505050505050565b60008060008061012085870312156140cd57600080fd5b843593506140de8660208701613d9e565b939693955050505060e082013591610100013590565b6020808252600d908201526c2727aa2fab20a624a220aa27a960991b604082015260600190565b60208082526012908201527115d2125511531254d517d11254d05093115160721b604082015260600190565b602080825260189082015277454d5054595f5749544844524157414c5f4144445245535360401b604082015260600190565b634e487b7160e01b600052604160045260246000fd5b6040516101e081016001600160401b03811182821017156141b2576141b2614179565b60405290565b604080519081016001600160401b03811182821017156141b2576141b2614179565b600082601f8301126141eb57600080fd5b604051604081018181106001600160401b038211171561420d5761420d614179565b806040525080604084018581111561422457600080fd5b845b8181101561424757803561423981613fba565b835260209283019201614226565b509195945050505050565b60006080828403121561426457600080fd5b604051604081018181106001600160401b038211171561428657614286614179565b604052905080601f8301841361429b57600080fd5b6142a36141b8565b8060408501868111156142b557600080fd5b855b818110156142cf5780358452602093840193016142b7565b508184526142dd87826141da565b60208501525050505092915050565b803560058110610b9657600080fd5b600060c0828403121561430d57600080fd5b604051606081018181106001600160401b038211171561432f5761432f614179565b60405261433c8484614252565b815261434a608084016142ec565b602082015260a09290920135604083015250919050565b60006080828403121561437357600080fd5b610d068383614252565b634e487b7160e01b600052603260045260246000fd5b8051610b9681613e27565b6000602082840312156143b057600080fd5b8151610d0681613e27565b60005b838110156143d65781810151838201526020016143be565b50506000910152565b600082516143f18184602087016143bb565b9190910192915050565b634e487b7160e01b600052601160045260246000fd5b80820180821115610ad957610ad96143fb565b8051610b9681613fba565b805160028110610b9657600080fd5b805160ff81168114610b9657600080fd5b80518015158114610b9657600080fd5b60006101e0828403121561447257600080fd5b61447a61418f565b825181526020830151602082015260408301516040820152606083015160608201526080830151608082015260a083015160a082015260c083015160c082015260e083015160e08201526101006144d2818501614393565b908201526101206144e4848201614424565b908201526101406144f6848201614424565b9082015261016061450884820161442f565b9082015261018061451a84820161443e565b908201526101a061452c84820161444f565b908201526101c061453e848201614424565b908201529392505050565b6001600160401b03818116838216019080821115612e0e57612e0e6143fb565b6020808252600a90820152691393d517d4d51052d15160b21b604082015260600190565b81810381811115610ad957610ad96143fb565b6000602082840312156145b257600080fd5b5051919050565b600581106145c9576145c9613fec565b9052565b6040818337604082016040820160005b600281101561460f5781356145f181613fba565b6001600160401b0316835260209283019291909101906001016145dd565b50505061461e608082016142ec565b61462b60808401826145b9565b5060a090810135910152565b60006103208201905088358252602089013560208301526040890135604083015260608901356060830152608089013561467081613e27565b6001600160a01b0316608083015260a089013561468c81613fba565b6001600160401b0390811660a084015260c08a0135906146ab82613fba565b1660c08301526146c160e0808401908b016145cd565b6101a06146d2818401828c016145cd565b508761026083015286610280830152856102a0830152846102c08301526147056102e08301856001600160a01b03169052565b6001600160401b03831661030083015298975050505050505050565b60006103208201905088358252602089013560208301526040890135604083015260608901356060830152608089013561475a81613e27565b6001600160a01b0316608083015260a089013561477681613fba565b6001600160401b03811660a08401525060c089013560c08301526146c160e0830160e08b016145cd565b8151805160c0830191908360005b60028110156147cd5782518252602092830192909101906001016147ae565b505050602090810151906040840160005b60028110156148045783516001600160401b0316825292820192908201906001016147de565b5050840151905061481860808401826145b9565b50604083015160a083015292915050565b60006020828403121561483b57600080fd5b610d06826142ec565b60006020828403121561485657600080fd5b610d068261444f565b634e487b7160e01b600052603160045260246000fd5b60208152600082518060208401526148948160408501602087016143bb565b601f01601f1916919091016040019291505056fed957cf2340073335d256f72a9ef89cf1a43c31143341a6a53575ef33e987beb8a164736f6c6343000811000a",
}

// RollupUserLogicTransitionalABI is the input ABI used to generate the binding from.
// Deprecated: Use RollupUserLogicTransitionalMetaData.ABI instead.
var RollupUserLogicTransitionalABI = RollupUserLogicTransitionalMetaData.ABI

// RollupUserLogicTransitionalBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use RollupUserLogicTransitionalMetaData.Bin instead.
var RollupUserLogicTransitionalBin = RollupUserLogicTransitionalMetaData.Bin

// DeployRollupUserLogicTransitional deploys a new Ethereum contract, binding an instance of RollupUserLogicTransitional to it.
func DeployRollupUserLogicTransitional(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *RollupUserLogicTransitional, error) {
	parsed, err := RollupUserLogicTransitionalMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(RollupUserLogicTransitionalBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &RollupUserLogicTransitional{RollupUserLogicTransitionalCaller: RollupUserLogicTransitionalCaller{contract: contract}, RollupUserLogicTransitionalTransactor: RollupUserLogicTransitionalTransactor{contract: contract}, RollupUserLogicTransitionalFilterer: RollupUserLogicTransitionalFilterer{contract: contract}}, nil
}

// RollupUserLogicTransitional is an auto generated Go binding around an Ethereum contract.
type RollupUserLogicTransitional struct {
	RollupUserLogicTransitionalCaller     // Read-only binding to the contract
	RollupUserLogicTransitionalTransactor // Write-only binding to the contract
	RollupUserLogicTransitionalFilterer   // Log filterer for contract events
}

// RollupUserLogicTransitionalCaller is an auto generated read-only Go binding around an Ethereum contract.
type RollupUserLogicTransitionalCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RollupUserLogicTransitionalTransactor is an auto generated write-only Go binding around an Ethereum contract.
type RollupUserLogicTransitionalTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RollupUserLogicTransitionalFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type RollupUserLogicTransitionalFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// RollupUserLogicTransitionalSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type RollupUserLogicTransitionalSession struct {
	Contract     *RollupUserLogicTransitional // Generic contract binding to set the session for
	CallOpts     bind.CallOpts                // Call options to use throughout this session
	TransactOpts bind.TransactOpts            // Transaction auth options to use throughout this session
}

// RollupUserLogicTransitionalCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type RollupUserLogicTransitionalCallerSession struct {
	Contract *RollupUserLogicTransitionalCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                      // Call options to use throughout this session
}

// RollupUserLogicTransitionalTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type RollupUserLogicTransitionalTransactorSession struct {
	Contract     *RollupUserLogicTransitionalTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                      // Transaction auth options to use throughout this session
}

// RollupUserLogicTransitionalRaw is an auto generated low-level Go binding around an Ethereum contract.
type RollupUserLogicTransitionalRaw struct {
	Contract *RollupUserLogicTransitional // Generic contract binding to access the raw methods on
}

// RollupUserLogicTransitionalCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type RollupUserLogicTransitionalCallerRaw struct {
	Contract *RollupUserLogicTransitionalCaller // Generic read-only contract binding to access the raw methods on
}

// RollupUserLogicTransitionalTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type RollupUserLogicTransitionalTransactorRaw struct {
	Contract *RollupUserLogicTransitionalTransactor // Generic write-only contract binding to access the raw methods on
}

// NewRollupUserLogicTransitional creates a new instance of RollupUserLogicTransitional, bound to a specific deployed contract.
func NewRollupUserLogicTransitional(address common.Address, backend bind.ContractBackend) (*RollupUserLogicTransitional, error) {
	contract, err := bindRollupUserLogicTransitional(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &RollupUserLogicTransitional{RollupUserLogicTransitionalCaller: RollupUserLogicTransitionalCaller{contract: contract}, RollupUserLogicTransitionalTransactor: RollupUserLogicTransitionalTransactor{contract: contract}, RollupUserLogicTransitionalFilterer: RollupUserLogicTransitionalFilterer{contract: contract}}, nil
}

// NewRollupUserLogicTransitionalCaller creates a new read-only instance of RollupUserLogicTransitional, bound to a specific deployed contract.
func NewRollupUserLogicTransitionalCaller(address common.Address, caller bind.ContractCaller) (*RollupUserLogicTransitionalCaller, error) {
	contract, err := bindRollupUserLogicTransitional(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &RollupUserLogicTransitionalCaller{contract: contract}, nil
}

// NewRollupUserLogicTransitionalTransactor creates a new write-only instance of RollupUserLogicTransitional, bound to a specific deployed contract.
func NewRollupUserLogicTransitionalTransactor(address common.Address, transactor bind.ContractTransactor) (*RollupUserLogicTransitionalTransactor, error) {
	contract, err := bindRollupUserLogicTransitional(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &RollupUserLogicTransitionalTransactor{contract: contract}, nil
}

// NewRollupUserLogicTransitionalFilterer creates a new log filterer instance of RollupUserLogicTransitional, bound to a specific deployed contract.
func NewRollupUserLogicTransitionalFilterer(address common.Address, filterer bind.ContractFilterer) (*RollupUserLogicTransitionalFilterer, error) {
	contract, err := bindRollupUserLogicTransitional(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &RollupUserLogicTransitionalFilterer{contract: contract}, nil
}

// bindRollupUserLogicTransitional binds a generic wrapper to an already deployed contract.
func bindRollupUserLogicTransitional(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := RollupUserLogicTransitionalMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _RollupUserLogicTransitional.Contract.RollupUserLogicTransitionalCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.RollupUserLogicTransitionalTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.RollupUserLogicTransitionalTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _RollupUserLogicTransitional.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.contract.Transact(opts, method, params...)
}

// StakerMap is a free data retrieval call binding the contract method 0xe8bd4922.
//
// Solidity: function _stakerMap(address ) view returns(uint256 amountStaked, bytes32 latestStakedAssertion, uint64 index, bool isStaked, address withdrawalAddress)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) StakerMap(opts *bind.CallOpts, arg0 common.Address) (struct {
	AmountStaked          *big.Int
	LatestStakedAssertion [32]byte
	Index                 uint64
	IsStaked              bool
	WithdrawalAddress     common.Address
}, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "_stakerMap", arg0)

	outstruct := new(struct {
		AmountStaked          *big.Int
		LatestStakedAssertion [32]byte
		Index                 uint64
		IsStaked              bool
		WithdrawalAddress     common.Address
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.AmountStaked = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.LatestStakedAssertion = *abi.ConvertType(out[1], new([32]byte)).(*[32]byte)
	outstruct.Index = *abi.ConvertType(out[2], new(uint64)).(*uint64)
	outstruct.IsStaked = *abi.ConvertType(out[3], new(bool)).(*bool)
	outstruct.WithdrawalAddress = *abi.ConvertType(out[4], new(common.Address)).(*common.Address)

	return *outstruct, err

}

// StakerMap is a free data retrieval call binding the contract method 0xe8bd4922.
//
// Solidity: function _stakerMap(address ) view returns(uint256 amountStaked, bytes32 latestStakedAssertion, uint64 index, bool isStaked, address withdrawalAddress)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) StakerMap(arg0 common.Address) (struct {
	AmountStaked          *big.Int
	LatestStakedAssertion [32]byte
	Index                 uint64
	IsStaked              bool
	WithdrawalAddress     common.Address
}, error) {
	return _RollupUserLogicTransitional.Contract.StakerMap(&_RollupUserLogicTransitional.CallOpts, arg0)
}

// StakerMap is a free data retrieval call binding the contract method 0xe8bd4922.
//
// Solidity: function _stakerMap(address ) view returns(uint256 amountStaked, bytes32 latestStakedAssertion, uint64 index, bool isStaked, address withdrawalAddress)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) StakerMap(arg0 common.Address) (struct {
	AmountStaked          *big.Int
	LatestStakedAssertion [32]byte
	Index                 uint64
	IsStaked              bool
	WithdrawalAddress     common.Address
}, error) {
	return _RollupUserLogicTransitional.Contract.StakerMap(&_RollupUserLogicTransitional.CallOpts, arg0)
}

// AmountStaked is a free data retrieval call binding the contract method 0xef40a670.
//
// Solidity: function amountStaked(address staker) view returns(uint256)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) AmountStaked(opts *bind.CallOpts, staker common.Address) (*big.Int, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "amountStaked", staker)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// AmountStaked is a free data retrieval call binding the contract method 0xef40a670.
//
// Solidity: function amountStaked(address staker) view returns(uint256)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) AmountStaked(staker common.Address) (*big.Int, error) {
	return _RollupUserLogicTransitional.Contract.AmountStaked(&_RollupUserLogicTransitional.CallOpts, staker)
}

// AmountStaked is a free data retrieval call binding the contract method 0xef40a670.
//
// Solidity: function amountStaked(address staker) view returns(uint256)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) AmountStaked(staker common.Address) (*big.Int, error) {
	return _RollupUserLogicTransitional.Contract.AmountStaked(&_RollupUserLogicTransitional.CallOpts, staker)
}

// AnyTrustFastConfirmer is a free data retrieval call binding the contract method 0x55840a58.
//
// Solidity: function anyTrustFastConfirmer() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) AnyTrustFastConfirmer(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "anyTrustFastConfirmer")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// AnyTrustFastConfirmer is a free data retrieval call binding the contract method 0x55840a58.
//
// Solidity: function anyTrustFastConfirmer() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) AnyTrustFastConfirmer() (common.Address, error) {
	return _RollupUserLogicTransitional.Contract.AnyTrustFastConfirmer(&_RollupUserLogicTransitional.CallOpts)
}

// AnyTrustFastConfirmer is a free data retrieval call binding the contract method 0x55840a58.
//
// Solidity: function anyTrustFastConfirmer() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) AnyTrustFastConfirmer() (common.Address, error) {
	return _RollupUserLogicTransitional.Contract.AnyTrustFastConfirmer(&_RollupUserLogicTransitional.CallOpts)
}

// BaseStake is a free data retrieval call binding the contract method 0x76e7e23b.
//
// Solidity: function baseStake() view returns(uint256)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) BaseStake(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "baseStake")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BaseStake is a free data retrieval call binding the contract method 0x76e7e23b.
//
// Solidity: function baseStake() view returns(uint256)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) BaseStake() (*big.Int, error) {
	return _RollupUserLogicTransitional.Contract.BaseStake(&_RollupUserLogicTransitional.CallOpts)
}

// BaseStake is a free data retrieval call binding the contract method 0x76e7e23b.
//
// Solidity: function baseStake() view returns(uint256)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) BaseStake() (*big.Int, error) {
	return _RollupUserLogicTransitional.Contract.BaseStake(&_RollupUserLogicTransitional.CallOpts)
}

// Bridge is a free data retrieval call binding the contract method 0xe78cea92.
//
// Solidity: function bridge() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) Bridge(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "bridge")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Bridge is a free data retrieval call binding the contract method 0xe78cea92.
//
// Solidity: function bridge() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) Bridge() (common.Address, error) {
	return _RollupUserLogicTransitional.Contract.Bridge(&_RollupUserLogicTransitional.CallOpts)
}

// Bridge is a free data retrieval call binding the contract method 0xe78cea92.
//
// Solidity: function bridge() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) Bridge() (common.Address, error) {
	return _RollupUserLogicTransitional.Contract.Bridge(&_RollupUserLogicTransitional.CallOpts)
}

// ChainId is a free data retrieval call binding the contract method 0x9a8a0592.
//
// Solidity: function chainId() view returns(uint256)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) ChainId(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "chainId")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// ChainId is a free data retrieval call binding the contract method 0x9a8a0592.
//
// Solidity: function chainId() view returns(uint256)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) ChainId() (*big.Int, error) {
	return _RollupUserLogicTransitional.Contract.ChainId(&_RollupUserLogicTransitional.CallOpts)
}

// ChainId is a free data retrieval call binding the contract method 0x9a8a0592.
//
// Solidity: function chainId() view returns(uint256)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) ChainId() (*big.Int, error) {
	return _RollupUserLogicTransitional.Contract.ChainId(&_RollupUserLogicTransitional.CallOpts)
}

// ChallengeGracePeriodBlocks is a free data retrieval call binding the contract method 0x3be680ea.
//
// Solidity: function challengeGracePeriodBlocks() view returns(uint64)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) ChallengeGracePeriodBlocks(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "challengeGracePeriodBlocks")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// ChallengeGracePeriodBlocks is a free data retrieval call binding the contract method 0x3be680ea.
//
// Solidity: function challengeGracePeriodBlocks() view returns(uint64)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) ChallengeGracePeriodBlocks() (uint64, error) {
	return _RollupUserLogicTransitional.Contract.ChallengeGracePeriodBlocks(&_RollupUserLogicTransitional.CallOpts)
}

// ChallengeGracePeriodBlocks is a free data retrieval call binding the contract method 0x3be680ea.
//
// Solidity: function challengeGracePeriodBlocks() view returns(uint64)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) ChallengeGracePeriodBlocks() (uint64, error) {
	return _RollupUserLogicTransitional.Contract.ChallengeGracePeriodBlocks(&_RollupUserLogicTransitional.CallOpts)
}

// ChallengeManager is a free data retrieval call binding the contract method 0x023a96fe.
//
// Solidity: function challengeManager() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) ChallengeManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "challengeManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ChallengeManager is a free data retrieval call binding the contract method 0x023a96fe.
//
// Solidity: function challengeManager() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) ChallengeManager() (common.Address, error) {
	return _RollupUserLogicTransitional.Contract.ChallengeManager(&_RollupUserLogicTransitional.CallOpts)
}

// ChallengeManager is a free data retrieval call binding the contract method 0x023a96fe.
//
// Solidity: function challengeManager() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) ChallengeManager() (common.Address, error) {
	return _RollupUserLogicTransitional.Contract.ChallengeManager(&_RollupUserLogicTransitional.CallOpts)
}

// ComputeAssertionHash is a free data retrieval call binding the contract method 0x33635fc2.
//
// Solidity: function computeAssertionHash(bytes32 prevAssertionHash, ((bytes32[2],uint64[2]),uint8,bytes32) state, bytes32 inboxAcc) pure returns(bytes32)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) ComputeAssertionHash(opts *bind.CallOpts, prevAssertionHash [32]byte, state AssertionState, inboxAcc [32]byte) ([32]byte, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "computeAssertionHash", prevAssertionHash, state, inboxAcc)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// ComputeAssertionHash is a free data retrieval call binding the contract method 0x33635fc2.
//
// Solidity: function computeAssertionHash(bytes32 prevAssertionHash, ((bytes32[2],uint64[2]),uint8,bytes32) state, bytes32 inboxAcc) pure returns(bytes32)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) ComputeAssertionHash(prevAssertionHash [32]byte, state AssertionState, inboxAcc [32]byte) ([32]byte, error) {
	return _RollupUserLogicTransitional.Contract.ComputeAssertionHash(&_RollupUserLogicTransitional.CallOpts, prevAssertionHash, state, inboxAcc)
}

// ComputeAssertionHash is a free data retrieval call binding the contract method 0x33635fc2.
//
// Solidity: function computeAssertionHash(bytes32 prevAssertionHash, ((bytes32[2],uint64[2]),uint8,bytes32) state, bytes32 inboxAcc) pure returns(bytes32)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) ComputeAssertionHash(prevAssertionHash [32]byte, state AssertionState, inboxAcc [32]byte) ([32]byte, error) {
	return _RollupUserLogicTransitional.Contract.ComputeAssertionHash(&_RollupUserLogicTransitional.CallOpts, prevAssertionHash, state, inboxAcc)
}

// ConfirmPeriodBlocks is a free data retrieval call binding the contract method 0x2e7acfa6.
//
// Solidity: function confirmPeriodBlocks() view returns(uint64)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) ConfirmPeriodBlocks(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "confirmPeriodBlocks")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// ConfirmPeriodBlocks is a free data retrieval call binding the contract method 0x2e7acfa6.
//
// Solidity: function confirmPeriodBlocks() view returns(uint64)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) ConfirmPeriodBlocks() (uint64, error) {
	return _RollupUserLogicTransitional.Contract.ConfirmPeriodBlocks(&_RollupUserLogicTransitional.CallOpts)
}

// ConfirmPeriodBlocks is a free data retrieval call binding the contract method 0x2e7acfa6.
//
// Solidity: function confirmPeriodBlocks() view returns(uint64)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) ConfirmPeriodBlocks() (uint64, error) {
	return _RollupUserLogicTransitional.Contract.ConfirmPeriodBlocks(&_RollupUserLogicTransitional.CallOpts)
}

// GenesisAssertionHash is a free data retrieval call binding the contract method 0x353325e0.
//
// Solidity: function genesisAssertionHash() pure returns(bytes32)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) GenesisAssertionHash(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "genesisAssertionHash")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// GenesisAssertionHash is a free data retrieval call binding the contract method 0x353325e0.
//
// Solidity: function genesisAssertionHash() pure returns(bytes32)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) GenesisAssertionHash() ([32]byte, error) {
	return _RollupUserLogicTransitional.Contract.GenesisAssertionHash(&_RollupUserLogicTransitional.CallOpts)
}

// GenesisAssertionHash is a free data retrieval call binding the contract method 0x353325e0.
//
// Solidity: function genesisAssertionHash() pure returns(bytes32)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) GenesisAssertionHash() ([32]byte, error) {
	return _RollupUserLogicTransitional.Contract.GenesisAssertionHash(&_RollupUserLogicTransitional.CallOpts)
}

// GetAssertion is a free data retrieval call binding the contract method 0x88302884.
//
// Solidity: function getAssertion(bytes32 assertionHash) view returns((uint64,uint64,uint64,bool,uint8,bytes32))
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) GetAssertion(opts *bind.CallOpts, assertionHash [32]byte) (AssertionNode, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "getAssertion", assertionHash)

	if err != nil {
		return *new(AssertionNode), err
	}

	out0 := *abi.ConvertType(out[0], new(AssertionNode)).(*AssertionNode)

	return out0, err

}

// GetAssertion is a free data retrieval call binding the contract method 0x88302884.
//
// Solidity: function getAssertion(bytes32 assertionHash) view returns((uint64,uint64,uint64,bool,uint8,bytes32))
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) GetAssertion(assertionHash [32]byte) (AssertionNode, error) {
	return _RollupUserLogicTransitional.Contract.GetAssertion(&_RollupUserLogicTransitional.CallOpts, assertionHash)
}

// GetAssertion is a free data retrieval call binding the contract method 0x88302884.
//
// Solidity: function getAssertion(bytes32 assertionHash) view returns((uint64,uint64,uint64,bool,uint8,bytes32))
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) GetAssertion(assertionHash [32]byte) (AssertionNode, error) {
	return _RollupUserLogicTransitional.Contract.GetAssertion(&_RollupUserLogicTransitional.CallOpts, assertionHash)
}

// GetAssertionCreationBlockForLogLookup is a free data retrieval call binding the contract method 0x13c56ca7.
//
// Solidity: function getAssertionCreationBlockForLogLookup(bytes32 assertionHash) view returns(uint256)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) GetAssertionCreationBlockForLogLookup(opts *bind.CallOpts, assertionHash [32]byte) (*big.Int, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "getAssertionCreationBlockForLogLookup", assertionHash)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// GetAssertionCreationBlockForLogLookup is a free data retrieval call binding the contract method 0x13c56ca7.
//
// Solidity: function getAssertionCreationBlockForLogLookup(bytes32 assertionHash) view returns(uint256)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) GetAssertionCreationBlockForLogLookup(assertionHash [32]byte) (*big.Int, error) {
	return _RollupUserLogicTransitional.Contract.GetAssertionCreationBlockForLogLookup(&_RollupUserLogicTransitional.CallOpts, assertionHash)
}

// GetAssertionCreationBlockForLogLookup is a free data retrieval call binding the contract method 0x13c56ca7.
//
// Solidity: function getAssertionCreationBlockForLogLookup(bytes32 assertionHash) view returns(uint256)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) GetAssertionCreationBlockForLogLookup(assertionHash [32]byte) (*big.Int, error) {
	return _RollupUserLogicTransitional.Contract.GetAssertionCreationBlockForLogLookup(&_RollupUserLogicTransitional.CallOpts, assertionHash)
}

// GetFirstChildCreationBlock is a free data retrieval call binding the contract method 0x11715585.
//
// Solidity: function getFirstChildCreationBlock(bytes32 assertionHash) view returns(uint64)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) GetFirstChildCreationBlock(opts *bind.CallOpts, assertionHash [32]byte) (uint64, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "getFirstChildCreationBlock", assertionHash)

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// GetFirstChildCreationBlock is a free data retrieval call binding the contract method 0x11715585.
//
// Solidity: function getFirstChildCreationBlock(bytes32 assertionHash) view returns(uint64)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) GetFirstChildCreationBlock(assertionHash [32]byte) (uint64, error) {
	return _RollupUserLogicTransitional.Contract.GetFirstChildCreationBlock(&_RollupUserLogicTransitional.CallOpts, assertionHash)
}

// GetFirstChildCreationBlock is a free data retrieval call binding the contract method 0x11715585.
//
// Solidity: function getFirstChildCreationBlock(bytes32 assertionHash) view returns(uint64)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) GetFirstChildCreationBlock(assertionHash [32]byte) (uint64, error) {
	return _RollupUserLogicTransitional.Contract.GetFirstChildCreationBlock(&_RollupUserLogicTransitional.CallOpts, assertionHash)
}

// GetSecondChildCreationBlock is a free data retrieval call binding the contract method 0x56bbc9e6.
//
// Solidity: function getSecondChildCreationBlock(bytes32 assertionHash) view returns(uint64)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) GetSecondChildCreationBlock(opts *bind.CallOpts, assertionHash [32]byte) (uint64, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "getSecondChildCreationBlock", assertionHash)

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// GetSecondChildCreationBlock is a free data retrieval call binding the contract method 0x56bbc9e6.
//
// Solidity: function getSecondChildCreationBlock(bytes32 assertionHash) view returns(uint64)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) GetSecondChildCreationBlock(assertionHash [32]byte) (uint64, error) {
	return _RollupUserLogicTransitional.Contract.GetSecondChildCreationBlock(&_RollupUserLogicTransitional.CallOpts, assertionHash)
}

// GetSecondChildCreationBlock is a free data retrieval call binding the contract method 0x56bbc9e6.
//
// Solidity: function getSecondChildCreationBlock(bytes32 assertionHash) view returns(uint64)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) GetSecondChildCreationBlock(assertionHash [32]byte) (uint64, error) {
	return _RollupUserLogicTransitional.Contract.GetSecondChildCreationBlock(&_RollupUserLogicTransitional.CallOpts, assertionHash)
}

// GetStaker is a free data retrieval call binding the contract method 0xa23c44b1.
//
// Solidity: function getStaker(address staker) view returns((uint256,bytes32,uint64,bool,address))
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) GetStaker(opts *bind.CallOpts, staker common.Address) (IRollupCoreStaker, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "getStaker", staker)

	if err != nil {
		return *new(IRollupCoreStaker), err
	}

	out0 := *abi.ConvertType(out[0], new(IRollupCoreStaker)).(*IRollupCoreStaker)

	return out0, err

}

// GetStaker is a free data retrieval call binding the contract method 0xa23c44b1.
//
// Solidity: function getStaker(address staker) view returns((uint256,bytes32,uint64,bool,address))
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) GetStaker(staker common.Address) (IRollupCoreStaker, error) {
	return _RollupUserLogicTransitional.Contract.GetStaker(&_RollupUserLogicTransitional.CallOpts, staker)
}

// GetStaker is a free data retrieval call binding the contract method 0xa23c44b1.
//
// Solidity: function getStaker(address staker) view returns((uint256,bytes32,uint64,bool,address))
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) GetStaker(staker common.Address) (IRollupCoreStaker, error) {
	return _RollupUserLogicTransitional.Contract.GetStaker(&_RollupUserLogicTransitional.CallOpts, staker)
}

// GetStakerAddress is a free data retrieval call binding the contract method 0x6ddd3744.
//
// Solidity: function getStakerAddress(uint64 stakerNum) view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) GetStakerAddress(opts *bind.CallOpts, stakerNum uint64) (common.Address, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "getStakerAddress", stakerNum)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetStakerAddress is a free data retrieval call binding the contract method 0x6ddd3744.
//
// Solidity: function getStakerAddress(uint64 stakerNum) view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) GetStakerAddress(stakerNum uint64) (common.Address, error) {
	return _RollupUserLogicTransitional.Contract.GetStakerAddress(&_RollupUserLogicTransitional.CallOpts, stakerNum)
}

// GetStakerAddress is a free data retrieval call binding the contract method 0x6ddd3744.
//
// Solidity: function getStakerAddress(uint64 stakerNum) view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) GetStakerAddress(stakerNum uint64) (common.Address, error) {
	return _RollupUserLogicTransitional.Contract.GetStakerAddress(&_RollupUserLogicTransitional.CallOpts, stakerNum)
}

// GetValidators is a free data retrieval call binding the contract method 0xb7ab4db5.
//
// Solidity: function getValidators() view returns(address[])
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) GetValidators(opts *bind.CallOpts) ([]common.Address, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "getValidators")

	if err != nil {
		return *new([]common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new([]common.Address)).(*[]common.Address)

	return out0, err

}

// GetValidators is a free data retrieval call binding the contract method 0xb7ab4db5.
//
// Solidity: function getValidators() view returns(address[])
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) GetValidators() ([]common.Address, error) {
	return _RollupUserLogicTransitional.Contract.GetValidators(&_RollupUserLogicTransitional.CallOpts)
}

// GetValidators is a free data retrieval call binding the contract method 0xb7ab4db5.
//
// Solidity: function getValidators() view returns(address[])
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) GetValidators() ([]common.Address, error) {
	return _RollupUserLogicTransitional.Contract.GetValidators(&_RollupUserLogicTransitional.CallOpts)
}

// Inbox is a free data retrieval call binding the contract method 0xfb0e722b.
//
// Solidity: function inbox() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) Inbox(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "inbox")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Inbox is a free data retrieval call binding the contract method 0xfb0e722b.
//
// Solidity: function inbox() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) Inbox() (common.Address, error) {
	return _RollupUserLogicTransitional.Contract.Inbox(&_RollupUserLogicTransitional.CallOpts)
}

// Inbox is a free data retrieval call binding the contract method 0xfb0e722b.
//
// Solidity: function inbox() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) Inbox() (common.Address, error) {
	return _RollupUserLogicTransitional.Contract.Inbox(&_RollupUserLogicTransitional.CallOpts)
}

// Initialize is a free data retrieval call binding the contract method 0xc4d66de8.
//
// Solidity: function initialize(address _stakeToken) view returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) Initialize(opts *bind.CallOpts, _stakeToken common.Address) error {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "initialize", _stakeToken)

	if err != nil {
		return err
	}

	return err

}

// Initialize is a free data retrieval call binding the contract method 0xc4d66de8.
//
// Solidity: function initialize(address _stakeToken) view returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) Initialize(_stakeToken common.Address) error {
	return _RollupUserLogicTransitional.Contract.Initialize(&_RollupUserLogicTransitional.CallOpts, _stakeToken)
}

// Initialize is a free data retrieval call binding the contract method 0xc4d66de8.
//
// Solidity: function initialize(address _stakeToken) view returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) Initialize(_stakeToken common.Address) error {
	return _RollupUserLogicTransitional.Contract.Initialize(&_RollupUserLogicTransitional.CallOpts, _stakeToken)
}

// IsFirstChild is a free data retrieval call binding the contract method 0x30836228.
//
// Solidity: function isFirstChild(bytes32 assertionHash) view returns(bool)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) IsFirstChild(opts *bind.CallOpts, assertionHash [32]byte) (bool, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "isFirstChild", assertionHash)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsFirstChild is a free data retrieval call binding the contract method 0x30836228.
//
// Solidity: function isFirstChild(bytes32 assertionHash) view returns(bool)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) IsFirstChild(assertionHash [32]byte) (bool, error) {
	return _RollupUserLogicTransitional.Contract.IsFirstChild(&_RollupUserLogicTransitional.CallOpts, assertionHash)
}

// IsFirstChild is a free data retrieval call binding the contract method 0x30836228.
//
// Solidity: function isFirstChild(bytes32 assertionHash) view returns(bool)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) IsFirstChild(assertionHash [32]byte) (bool, error) {
	return _RollupUserLogicTransitional.Contract.IsFirstChild(&_RollupUserLogicTransitional.CallOpts, assertionHash)
}

// IsPending is a free data retrieval call binding the contract method 0xe531d8c7.
//
// Solidity: function isPending(bytes32 assertionHash) view returns(bool)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) IsPending(opts *bind.CallOpts, assertionHash [32]byte) (bool, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "isPending", assertionHash)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsPending is a free data retrieval call binding the contract method 0xe531d8c7.
//
// Solidity: function isPending(bytes32 assertionHash) view returns(bool)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) IsPending(assertionHash [32]byte) (bool, error) {
	return _RollupUserLogicTransitional.Contract.IsPending(&_RollupUserLogicTransitional.CallOpts, assertionHash)
}

// IsPending is a free data retrieval call binding the contract method 0xe531d8c7.
//
// Solidity: function isPending(bytes32 assertionHash) view returns(bool)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) IsPending(assertionHash [32]byte) (bool, error) {
	return _RollupUserLogicTransitional.Contract.IsPending(&_RollupUserLogicTransitional.CallOpts, assertionHash)
}

// IsStaked is a free data retrieval call binding the contract method 0x6177fd18.
//
// Solidity: function isStaked(address staker) view returns(bool)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) IsStaked(opts *bind.CallOpts, staker common.Address) (bool, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "isStaked", staker)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsStaked is a free data retrieval call binding the contract method 0x6177fd18.
//
// Solidity: function isStaked(address staker) view returns(bool)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) IsStaked(staker common.Address) (bool, error) {
	return _RollupUserLogicTransitional.Contract.IsStaked(&_RollupUserLogicTransitional.CallOpts, staker)
}

// IsStaked is a free data retrieval call binding the contract method 0x6177fd18.
//
// Solidity: function isStaked(address staker) view returns(bool)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) IsStaked(staker common.Address) (bool, error) {
	return _RollupUserLogicTransitional.Contract.IsStaked(&_RollupUserLogicTransitional.CallOpts, staker)
}

// IsValidator is a free data retrieval call binding the contract method 0xfacd743b.
//
// Solidity: function isValidator(address validator) view returns(bool)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) IsValidator(opts *bind.CallOpts, validator common.Address) (bool, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "isValidator", validator)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsValidator is a free data retrieval call binding the contract method 0xfacd743b.
//
// Solidity: function isValidator(address validator) view returns(bool)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) IsValidator(validator common.Address) (bool, error) {
	return _RollupUserLogicTransitional.Contract.IsValidator(&_RollupUserLogicTransitional.CallOpts, validator)
}

// IsValidator is a free data retrieval call binding the contract method 0xfacd743b.
//
// Solidity: function isValidator(address validator) view returns(bool)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) IsValidator(validator common.Address) (bool, error) {
	return _RollupUserLogicTransitional.Contract.IsValidator(&_RollupUserLogicTransitional.CallOpts, validator)
}

// LatestConfirmed is a free data retrieval call binding the contract method 0x65f7f80d.
//
// Solidity: function latestConfirmed() view returns(bytes32)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) LatestConfirmed(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "latestConfirmed")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// LatestConfirmed is a free data retrieval call binding the contract method 0x65f7f80d.
//
// Solidity: function latestConfirmed() view returns(bytes32)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) LatestConfirmed() ([32]byte, error) {
	return _RollupUserLogicTransitional.Contract.LatestConfirmed(&_RollupUserLogicTransitional.CallOpts)
}

// LatestConfirmed is a free data retrieval call binding the contract method 0x65f7f80d.
//
// Solidity: function latestConfirmed() view returns(bytes32)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) LatestConfirmed() ([32]byte, error) {
	return _RollupUserLogicTransitional.Contract.LatestConfirmed(&_RollupUserLogicTransitional.CallOpts)
}

// LatestStakedAssertion is a free data retrieval call binding the contract method 0x2abdd230.
//
// Solidity: function latestStakedAssertion(address staker) view returns(bytes32)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) LatestStakedAssertion(opts *bind.CallOpts, staker common.Address) ([32]byte, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "latestStakedAssertion", staker)

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// LatestStakedAssertion is a free data retrieval call binding the contract method 0x2abdd230.
//
// Solidity: function latestStakedAssertion(address staker) view returns(bytes32)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) LatestStakedAssertion(staker common.Address) ([32]byte, error) {
	return _RollupUserLogicTransitional.Contract.LatestStakedAssertion(&_RollupUserLogicTransitional.CallOpts, staker)
}

// LatestStakedAssertion is a free data retrieval call binding the contract method 0x2abdd230.
//
// Solidity: function latestStakedAssertion(address staker) view returns(bytes32)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) LatestStakedAssertion(staker common.Address) ([32]byte, error) {
	return _RollupUserLogicTransitional.Contract.LatestStakedAssertion(&_RollupUserLogicTransitional.CallOpts, staker)
}

// LoserStakeEscrow is a free data retrieval call binding the contract method 0xf065de3f.
//
// Solidity: function loserStakeEscrow() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) LoserStakeEscrow(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "loserStakeEscrow")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// LoserStakeEscrow is a free data retrieval call binding the contract method 0xf065de3f.
//
// Solidity: function loserStakeEscrow() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) LoserStakeEscrow() (common.Address, error) {
	return _RollupUserLogicTransitional.Contract.LoserStakeEscrow(&_RollupUserLogicTransitional.CallOpts)
}

// LoserStakeEscrow is a free data retrieval call binding the contract method 0xf065de3f.
//
// Solidity: function loserStakeEscrow() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) LoserStakeEscrow() (common.Address, error) {
	return _RollupUserLogicTransitional.Contract.LoserStakeEscrow(&_RollupUserLogicTransitional.CallOpts)
}

// MelConfig is a free data retrieval call binding the contract method 0xfe1902f5.
//
// Solidity: function melConfig() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) MelConfig(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "melConfig")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// MelConfig is a free data retrieval call binding the contract method 0xfe1902f5.
//
// Solidity: function melConfig() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) MelConfig() (common.Address, error) {
	return _RollupUserLogicTransitional.Contract.MelConfig(&_RollupUserLogicTransitional.CallOpts)
}

// MelConfig is a free data retrieval call binding the contract method 0xfe1902f5.
//
// Solidity: function melConfig() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) MelConfig() (common.Address, error) {
	return _RollupUserLogicTransitional.Contract.MelConfig(&_RollupUserLogicTransitional.CallOpts)
}

// MinimumAssertionPeriod is a free data retrieval call binding the contract method 0x45e38b64.
//
// Solidity: function minimumAssertionPeriod() view returns(uint256)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) MinimumAssertionPeriod(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "minimumAssertionPeriod")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MinimumAssertionPeriod is a free data retrieval call binding the contract method 0x45e38b64.
//
// Solidity: function minimumAssertionPeriod() view returns(uint256)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) MinimumAssertionPeriod() (*big.Int, error) {
	return _RollupUserLogicTransitional.Contract.MinimumAssertionPeriod(&_RollupUserLogicTransitional.CallOpts)
}

// MinimumAssertionPeriod is a free data retrieval call binding the contract method 0x45e38b64.
//
// Solidity: function minimumAssertionPeriod() view returns(uint256)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) MinimumAssertionPeriod() (*big.Int, error) {
	return _RollupUserLogicTransitional.Contract.MinimumAssertionPeriod(&_RollupUserLogicTransitional.CallOpts)
}

// Outbox is a free data retrieval call binding the contract method 0xce11e6ab.
//
// Solidity: function outbox() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) Outbox(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "outbox")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Outbox is a free data retrieval call binding the contract method 0xce11e6ab.
//
// Solidity: function outbox() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) Outbox() (common.Address, error) {
	return _RollupUserLogicTransitional.Contract.Outbox(&_RollupUserLogicTransitional.CallOpts)
}

// Outbox is a free data retrieval call binding the contract method 0xce11e6ab.
//
// Solidity: function outbox() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) Outbox() (common.Address, error) {
	return _RollupUserLogicTransitional.Contract.Outbox(&_RollupUserLogicTransitional.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) Owner() (common.Address, error) {
	return _RollupUserLogicTransitional.Contract.Owner(&_RollupUserLogicTransitional.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) Owner() (common.Address, error) {
	return _RollupUserLogicTransitional.Contract.Owner(&_RollupUserLogicTransitional.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) Paused(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "paused")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) Paused() (bool, error) {
	return _RollupUserLogicTransitional.Contract.Paused(&_RollupUserLogicTransitional.CallOpts)
}

// Paused is a free data retrieval call binding the contract method 0x5c975abb.
//
// Solidity: function paused() view returns(bool)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) Paused() (bool, error) {
	return _RollupUserLogicTransitional.Contract.Paused(&_RollupUserLogicTransitional.CallOpts)
}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) ProxiableUUID(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "proxiableUUID")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) ProxiableUUID() ([32]byte, error) {
	return _RollupUserLogicTransitional.Contract.ProxiableUUID(&_RollupUserLogicTransitional.CallOpts)
}

// ProxiableUUID is a free data retrieval call binding the contract method 0x52d1902d.
//
// Solidity: function proxiableUUID() view returns(bytes32)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) ProxiableUUID() ([32]byte, error) {
	return _RollupUserLogicTransitional.Contract.ProxiableUUID(&_RollupUserLogicTransitional.CallOpts)
}

// RollupDeploymentBlock is a free data retrieval call binding the contract method 0x1b1689e9.
//
// Solidity: function rollupDeploymentBlock() view returns(uint256)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) RollupDeploymentBlock(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "rollupDeploymentBlock")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// RollupDeploymentBlock is a free data retrieval call binding the contract method 0x1b1689e9.
//
// Solidity: function rollupDeploymentBlock() view returns(uint256)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) RollupDeploymentBlock() (*big.Int, error) {
	return _RollupUserLogicTransitional.Contract.RollupDeploymentBlock(&_RollupUserLogicTransitional.CallOpts)
}

// RollupDeploymentBlock is a free data retrieval call binding the contract method 0x1b1689e9.
//
// Solidity: function rollupDeploymentBlock() view returns(uint256)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) RollupDeploymentBlock() (*big.Int, error) {
	return _RollupUserLogicTransitional.Contract.RollupDeploymentBlock(&_RollupUserLogicTransitional.CallOpts)
}

// RollupEventInbox is a free data retrieval call binding the contract method 0xaa38a6e7.
//
// Solidity: function rollupEventInbox() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) RollupEventInbox(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "rollupEventInbox")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// RollupEventInbox is a free data retrieval call binding the contract method 0xaa38a6e7.
//
// Solidity: function rollupEventInbox() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) RollupEventInbox() (common.Address, error) {
	return _RollupUserLogicTransitional.Contract.RollupEventInbox(&_RollupUserLogicTransitional.CallOpts)
}

// RollupEventInbox is a free data retrieval call binding the contract method 0xaa38a6e7.
//
// Solidity: function rollupEventInbox() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) RollupEventInbox() (common.Address, error) {
	return _RollupUserLogicTransitional.Contract.RollupEventInbox(&_RollupUserLogicTransitional.CallOpts)
}

// SequencerInbox is a free data retrieval call binding the contract method 0xee35f327.
//
// Solidity: function sequencerInbox() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) SequencerInbox(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "sequencerInbox")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// SequencerInbox is a free data retrieval call binding the contract method 0xee35f327.
//
// Solidity: function sequencerInbox() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) SequencerInbox() (common.Address, error) {
	return _RollupUserLogicTransitional.Contract.SequencerInbox(&_RollupUserLogicTransitional.CallOpts)
}

// SequencerInbox is a free data retrieval call binding the contract method 0xee35f327.
//
// Solidity: function sequencerInbox() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) SequencerInbox() (common.Address, error) {
	return _RollupUserLogicTransitional.Contract.SequencerInbox(&_RollupUserLogicTransitional.CallOpts)
}

// StakeToken is a free data retrieval call binding the contract method 0x51ed6a30.
//
// Solidity: function stakeToken() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) StakeToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "stakeToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// StakeToken is a free data retrieval call binding the contract method 0x51ed6a30.
//
// Solidity: function stakeToken() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) StakeToken() (common.Address, error) {
	return _RollupUserLogicTransitional.Contract.StakeToken(&_RollupUserLogicTransitional.CallOpts)
}

// StakeToken is a free data retrieval call binding the contract method 0x51ed6a30.
//
// Solidity: function stakeToken() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) StakeToken() (common.Address, error) {
	return _RollupUserLogicTransitional.Contract.StakeToken(&_RollupUserLogicTransitional.CallOpts)
}

// StakerCount is a free data retrieval call binding the contract method 0xdff69787.
//
// Solidity: function stakerCount() view returns(uint64)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) StakerCount(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "stakerCount")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// StakerCount is a free data retrieval call binding the contract method 0xdff69787.
//
// Solidity: function stakerCount() view returns(uint64)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) StakerCount() (uint64, error) {
	return _RollupUserLogicTransitional.Contract.StakerCount(&_RollupUserLogicTransitional.CallOpts)
}

// StakerCount is a free data retrieval call binding the contract method 0xdff69787.
//
// Solidity: function stakerCount() view returns(uint64)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) StakerCount() (uint64, error) {
	return _RollupUserLogicTransitional.Contract.StakerCount(&_RollupUserLogicTransitional.CallOpts)
}

// TotalWithdrawableFunds is a free data retrieval call binding the contract method 0x71ef232c.
//
// Solidity: function totalWithdrawableFunds() view returns(uint256)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) TotalWithdrawableFunds(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "totalWithdrawableFunds")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalWithdrawableFunds is a free data retrieval call binding the contract method 0x71ef232c.
//
// Solidity: function totalWithdrawableFunds() view returns(uint256)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) TotalWithdrawableFunds() (*big.Int, error) {
	return _RollupUserLogicTransitional.Contract.TotalWithdrawableFunds(&_RollupUserLogicTransitional.CallOpts)
}

// TotalWithdrawableFunds is a free data retrieval call binding the contract method 0x71ef232c.
//
// Solidity: function totalWithdrawableFunds() view returns(uint256)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) TotalWithdrawableFunds() (*big.Int, error) {
	return _RollupUserLogicTransitional.Contract.TotalWithdrawableFunds(&_RollupUserLogicTransitional.CallOpts)
}

// ValidateAssertionHash is a free data retrieval call binding the contract method 0xe51019a6.
//
// Solidity: function validateAssertionHash(bytes32 assertionHash, ((bytes32[2],uint64[2]),uint8,bytes32) state, bytes32 prevAssertionHash, bytes32 inboxAcc) pure returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) ValidateAssertionHash(opts *bind.CallOpts, assertionHash [32]byte, state AssertionState, prevAssertionHash [32]byte, inboxAcc [32]byte) error {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "validateAssertionHash", assertionHash, state, prevAssertionHash, inboxAcc)

	if err != nil {
		return err
	}

	return err

}

// ValidateAssertionHash is a free data retrieval call binding the contract method 0xe51019a6.
//
// Solidity: function validateAssertionHash(bytes32 assertionHash, ((bytes32[2],uint64[2]),uint8,bytes32) state, bytes32 prevAssertionHash, bytes32 inboxAcc) pure returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) ValidateAssertionHash(assertionHash [32]byte, state AssertionState, prevAssertionHash [32]byte, inboxAcc [32]byte) error {
	return _RollupUserLogicTransitional.Contract.ValidateAssertionHash(&_RollupUserLogicTransitional.CallOpts, assertionHash, state, prevAssertionHash, inboxAcc)
}

// ValidateAssertionHash is a free data retrieval call binding the contract method 0xe51019a6.
//
// Solidity: function validateAssertionHash(bytes32 assertionHash, ((bytes32[2],uint64[2]),uint8,bytes32) state, bytes32 prevAssertionHash, bytes32 inboxAcc) pure returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) ValidateAssertionHash(assertionHash [32]byte, state AssertionState, prevAssertionHash [32]byte, inboxAcc [32]byte) error {
	return _RollupUserLogicTransitional.Contract.ValidateAssertionHash(&_RollupUserLogicTransitional.CallOpts, assertionHash, state, prevAssertionHash, inboxAcc)
}

// ValidateConfig04972af9 is a free data retrieval call binding the contract method 0x04972af9.
//
// Solidity: function validateConfig(bytes32 assertionHash, (bytes32,uint256,address,uint64,uint64) configData) view returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) ValidateConfig04972af9(opts *bind.CallOpts, assertionHash [32]byte, configData LegacyConfigData) error {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "validateConfig", assertionHash, configData)

	if err != nil {
		return err
	}

	return err

}

// ValidateConfig04972af9 is a free data retrieval call binding the contract method 0x04972af9.
//
// Solidity: function validateConfig(bytes32 assertionHash, (bytes32,uint256,address,uint64,uint64) configData) view returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) ValidateConfig04972af9(assertionHash [32]byte, configData LegacyConfigData) error {
	return _RollupUserLogicTransitional.Contract.ValidateConfig04972af9(&_RollupUserLogicTransitional.CallOpts, assertionHash, configData)
}

// ValidateConfig04972af9 is a free data retrieval call binding the contract method 0x04972af9.
//
// Solidity: function validateConfig(bytes32 assertionHash, (bytes32,uint256,address,uint64,uint64) configData) view returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) ValidateConfig04972af9(assertionHash [32]byte, configData LegacyConfigData) error {
	return _RollupUserLogicTransitional.Contract.ValidateConfig04972af9(&_RollupUserLogicTransitional.CallOpts, assertionHash, configData)
}

// ValidateConfigd13666eb is a free data retrieval call binding the contract method 0xd13666eb.
//
// Solidity: function validateConfig(bytes32 assertionHash, (bytes32,uint256,address,uint64,bytes32) configData) view returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) ValidateConfigd13666eb(opts *bind.CallOpts, assertionHash [32]byte, configData ConfigData) error {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "validateConfig0", assertionHash, configData)

	if err != nil {
		return err
	}

	return err

}

// ValidateConfigd13666eb is a free data retrieval call binding the contract method 0xd13666eb.
//
// Solidity: function validateConfig(bytes32 assertionHash, (bytes32,uint256,address,uint64,bytes32) configData) view returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) ValidateConfigd13666eb(assertionHash [32]byte, configData ConfigData) error {
	return _RollupUserLogicTransitional.Contract.ValidateConfigd13666eb(&_RollupUserLogicTransitional.CallOpts, assertionHash, configData)
}

// ValidateConfigd13666eb is a free data retrieval call binding the contract method 0xd13666eb.
//
// Solidity: function validateConfig(bytes32 assertionHash, (bytes32,uint256,address,uint64,bytes32) configData) view returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) ValidateConfigd13666eb(assertionHash [32]byte, configData ConfigData) error {
	return _RollupUserLogicTransitional.Contract.ValidateConfigd13666eb(&_RollupUserLogicTransitional.CallOpts, assertionHash, configData)
}

// ValidatorAfkBlocks is a free data retrieval call binding the contract method 0xe6b3082c.
//
// Solidity: function validatorAfkBlocks() view returns(uint64)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) ValidatorAfkBlocks(opts *bind.CallOpts) (uint64, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "validatorAfkBlocks")

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// ValidatorAfkBlocks is a free data retrieval call binding the contract method 0xe6b3082c.
//
// Solidity: function validatorAfkBlocks() view returns(uint64)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) ValidatorAfkBlocks() (uint64, error) {
	return _RollupUserLogicTransitional.Contract.ValidatorAfkBlocks(&_RollupUserLogicTransitional.CallOpts)
}

// ValidatorAfkBlocks is a free data retrieval call binding the contract method 0xe6b3082c.
//
// Solidity: function validatorAfkBlocks() view returns(uint64)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) ValidatorAfkBlocks() (uint64, error) {
	return _RollupUserLogicTransitional.Contract.ValidatorAfkBlocks(&_RollupUserLogicTransitional.CallOpts)
}

// ValidatorWalletCreator is a free data retrieval call binding the contract method 0xbc45e0ae.
//
// Solidity: function validatorWalletCreator() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) ValidatorWalletCreator(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "validatorWalletCreator")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ValidatorWalletCreator is a free data retrieval call binding the contract method 0xbc45e0ae.
//
// Solidity: function validatorWalletCreator() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) ValidatorWalletCreator() (common.Address, error) {
	return _RollupUserLogicTransitional.Contract.ValidatorWalletCreator(&_RollupUserLogicTransitional.CallOpts)
}

// ValidatorWalletCreator is a free data retrieval call binding the contract method 0xbc45e0ae.
//
// Solidity: function validatorWalletCreator() view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) ValidatorWalletCreator() (common.Address, error) {
	return _RollupUserLogicTransitional.Contract.ValidatorWalletCreator(&_RollupUserLogicTransitional.CallOpts)
}

// ValidatorWhitelistDisabled is a free data retrieval call binding the contract method 0x12ab3d3b.
//
// Solidity: function validatorWhitelistDisabled() view returns(bool)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) ValidatorWhitelistDisabled(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "validatorWhitelistDisabled")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// ValidatorWhitelistDisabled is a free data retrieval call binding the contract method 0x12ab3d3b.
//
// Solidity: function validatorWhitelistDisabled() view returns(bool)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) ValidatorWhitelistDisabled() (bool, error) {
	return _RollupUserLogicTransitional.Contract.ValidatorWhitelistDisabled(&_RollupUserLogicTransitional.CallOpts)
}

// ValidatorWhitelistDisabled is a free data retrieval call binding the contract method 0x12ab3d3b.
//
// Solidity: function validatorWhitelistDisabled() view returns(bool)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) ValidatorWhitelistDisabled() (bool, error) {
	return _RollupUserLogicTransitional.Contract.ValidatorWhitelistDisabled(&_RollupUserLogicTransitional.CallOpts)
}

// WasmModuleRoot is a free data retrieval call binding the contract method 0x8ee1a126.
//
// Solidity: function wasmModuleRoot() view returns(bytes32)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) WasmModuleRoot(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "wasmModuleRoot")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// WasmModuleRoot is a free data retrieval call binding the contract method 0x8ee1a126.
//
// Solidity: function wasmModuleRoot() view returns(bytes32)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) WasmModuleRoot() ([32]byte, error) {
	return _RollupUserLogicTransitional.Contract.WasmModuleRoot(&_RollupUserLogicTransitional.CallOpts)
}

// WasmModuleRoot is a free data retrieval call binding the contract method 0x8ee1a126.
//
// Solidity: function wasmModuleRoot() view returns(bytes32)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) WasmModuleRoot() ([32]byte, error) {
	return _RollupUserLogicTransitional.Contract.WasmModuleRoot(&_RollupUserLogicTransitional.CallOpts)
}

// WithdrawableFunds is a free data retrieval call binding the contract method 0x2f30cabd.
//
// Solidity: function withdrawableFunds(address user) view returns(uint256)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) WithdrawableFunds(opts *bind.CallOpts, user common.Address) (*big.Int, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "withdrawableFunds", user)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// WithdrawableFunds is a free data retrieval call binding the contract method 0x2f30cabd.
//
// Solidity: function withdrawableFunds(address user) view returns(uint256)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) WithdrawableFunds(user common.Address) (*big.Int, error) {
	return _RollupUserLogicTransitional.Contract.WithdrawableFunds(&_RollupUserLogicTransitional.CallOpts, user)
}

// WithdrawableFunds is a free data retrieval call binding the contract method 0x2f30cabd.
//
// Solidity: function withdrawableFunds(address user) view returns(uint256)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) WithdrawableFunds(user common.Address) (*big.Int, error) {
	return _RollupUserLogicTransitional.Contract.WithdrawableFunds(&_RollupUserLogicTransitional.CallOpts, user)
}

// WithdrawalAddress is a free data retrieval call binding the contract method 0x84728cd0.
//
// Solidity: function withdrawalAddress(address staker) view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCaller) WithdrawalAddress(opts *bind.CallOpts, staker common.Address) (common.Address, error) {
	var out []interface{}
	err := _RollupUserLogicTransitional.contract.Call(opts, &out, "withdrawalAddress", staker)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// WithdrawalAddress is a free data retrieval call binding the contract method 0x84728cd0.
//
// Solidity: function withdrawalAddress(address staker) view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) WithdrawalAddress(staker common.Address) (common.Address, error) {
	return _RollupUserLogicTransitional.Contract.WithdrawalAddress(&_RollupUserLogicTransitional.CallOpts, staker)
}

// WithdrawalAddress is a free data retrieval call binding the contract method 0x84728cd0.
//
// Solidity: function withdrawalAddress(address staker) view returns(address)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalCallerSession) WithdrawalAddress(staker common.Address) (common.Address, error) {
	return _RollupUserLogicTransitional.Contract.WithdrawalAddress(&_RollupUserLogicTransitional.CallOpts, staker)
}

// AddToDeposit is a paid mutator transaction binding the contract method 0x685f5ecc.
//
// Solidity: function addToDeposit(address stakerAddress, address expectedWithdrawalAddress, uint256 tokenAmount) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactor) AddToDeposit(opts *bind.TransactOpts, stakerAddress common.Address, expectedWithdrawalAddress common.Address, tokenAmount *big.Int) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.contract.Transact(opts, "addToDeposit", stakerAddress, expectedWithdrawalAddress, tokenAmount)
}

// AddToDeposit is a paid mutator transaction binding the contract method 0x685f5ecc.
//
// Solidity: function addToDeposit(address stakerAddress, address expectedWithdrawalAddress, uint256 tokenAmount) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) AddToDeposit(stakerAddress common.Address, expectedWithdrawalAddress common.Address, tokenAmount *big.Int) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.AddToDeposit(&_RollupUserLogicTransitional.TransactOpts, stakerAddress, expectedWithdrawalAddress, tokenAmount)
}

// AddToDeposit is a paid mutator transaction binding the contract method 0x685f5ecc.
//
// Solidity: function addToDeposit(address stakerAddress, address expectedWithdrawalAddress, uint256 tokenAmount) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactorSession) AddToDeposit(stakerAddress common.Address, expectedWithdrawalAddress common.Address, tokenAmount *big.Int) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.AddToDeposit(&_RollupUserLogicTransitional.TransactOpts, stakerAddress, expectedWithdrawalAddress, tokenAmount)
}

// ConfirmAssertion10b98a35 is a paid mutator transaction binding the contract method 0x10b98a35.
//
// Solidity: function confirmAssertion(bytes32 assertionHash, bytes32 prevAssertionHash, ((bytes32[2],uint64[2]),uint8,bytes32) confirmState, bytes32 winningEdgeId, (bytes32,uint256,address,uint64,uint64) prevConfig, bytes32 inboxAcc) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactor) ConfirmAssertion10b98a35(opts *bind.TransactOpts, assertionHash [32]byte, prevAssertionHash [32]byte, confirmState AssertionState, winningEdgeId [32]byte, prevConfig LegacyConfigData, inboxAcc [32]byte) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.contract.Transact(opts, "confirmAssertion", assertionHash, prevAssertionHash, confirmState, winningEdgeId, prevConfig, inboxAcc)
}

// ConfirmAssertion10b98a35 is a paid mutator transaction binding the contract method 0x10b98a35.
//
// Solidity: function confirmAssertion(bytes32 assertionHash, bytes32 prevAssertionHash, ((bytes32[2],uint64[2]),uint8,bytes32) confirmState, bytes32 winningEdgeId, (bytes32,uint256,address,uint64,uint64) prevConfig, bytes32 inboxAcc) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) ConfirmAssertion10b98a35(assertionHash [32]byte, prevAssertionHash [32]byte, confirmState AssertionState, winningEdgeId [32]byte, prevConfig LegacyConfigData, inboxAcc [32]byte) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.ConfirmAssertion10b98a35(&_RollupUserLogicTransitional.TransactOpts, assertionHash, prevAssertionHash, confirmState, winningEdgeId, prevConfig, inboxAcc)
}

// ConfirmAssertion10b98a35 is a paid mutator transaction binding the contract method 0x10b98a35.
//
// Solidity: function confirmAssertion(bytes32 assertionHash, bytes32 prevAssertionHash, ((bytes32[2],uint64[2]),uint8,bytes32) confirmState, bytes32 winningEdgeId, (bytes32,uint256,address,uint64,uint64) prevConfig, bytes32 inboxAcc) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactorSession) ConfirmAssertion10b98a35(assertionHash [32]byte, prevAssertionHash [32]byte, confirmState AssertionState, winningEdgeId [32]byte, prevConfig LegacyConfigData, inboxAcc [32]byte) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.ConfirmAssertion10b98a35(&_RollupUserLogicTransitional.TransactOpts, assertionHash, prevAssertionHash, confirmState, winningEdgeId, prevConfig, inboxAcc)
}

// ConfirmAssertionb1b81e4a is a paid mutator transaction binding the contract method 0xb1b81e4a.
//
// Solidity: function confirmAssertion(bytes32 assertionHash, bytes32 prevAssertionHash, ((bytes32[2],uint64[2]),uint8,bytes32) confirmState, bytes32 winningEdgeId, (bytes32,uint256,address,uint64,bytes32) prevConfig, bytes32 inboxAcc) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactor) ConfirmAssertionb1b81e4a(opts *bind.TransactOpts, assertionHash [32]byte, prevAssertionHash [32]byte, confirmState AssertionState, winningEdgeId [32]byte, prevConfig ConfigData, inboxAcc [32]byte) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.contract.Transact(opts, "confirmAssertion0", assertionHash, prevAssertionHash, confirmState, winningEdgeId, prevConfig, inboxAcc)
}

// ConfirmAssertionb1b81e4a is a paid mutator transaction binding the contract method 0xb1b81e4a.
//
// Solidity: function confirmAssertion(bytes32 assertionHash, bytes32 prevAssertionHash, ((bytes32[2],uint64[2]),uint8,bytes32) confirmState, bytes32 winningEdgeId, (bytes32,uint256,address,uint64,bytes32) prevConfig, bytes32 inboxAcc) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) ConfirmAssertionb1b81e4a(assertionHash [32]byte, prevAssertionHash [32]byte, confirmState AssertionState, winningEdgeId [32]byte, prevConfig ConfigData, inboxAcc [32]byte) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.ConfirmAssertionb1b81e4a(&_RollupUserLogicTransitional.TransactOpts, assertionHash, prevAssertionHash, confirmState, winningEdgeId, prevConfig, inboxAcc)
}

// ConfirmAssertionb1b81e4a is a paid mutator transaction binding the contract method 0xb1b81e4a.
//
// Solidity: function confirmAssertion(bytes32 assertionHash, bytes32 prevAssertionHash, ((bytes32[2],uint64[2]),uint8,bytes32) confirmState, bytes32 winningEdgeId, (bytes32,uint256,address,uint64,bytes32) prevConfig, bytes32 inboxAcc) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactorSession) ConfirmAssertionb1b81e4a(assertionHash [32]byte, prevAssertionHash [32]byte, confirmState AssertionState, winningEdgeId [32]byte, prevConfig ConfigData, inboxAcc [32]byte) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.ConfirmAssertionb1b81e4a(&_RollupUserLogicTransitional.TransactOpts, assertionHash, prevAssertionHash, confirmState, winningEdgeId, prevConfig, inboxAcc)
}

// FastConfirmAssertion is a paid mutator transaction binding the contract method 0x6096686d.
//
// Solidity: function fastConfirmAssertion(bytes32 assertionHash, bytes32 parentAssertionHash, ((bytes32[2],uint64[2]),uint8,bytes32) confirmState, bytes32 inboxAcc) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactor) FastConfirmAssertion(opts *bind.TransactOpts, assertionHash [32]byte, parentAssertionHash [32]byte, confirmState AssertionState, inboxAcc [32]byte) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.contract.Transact(opts, "fastConfirmAssertion", assertionHash, parentAssertionHash, confirmState, inboxAcc)
}

// FastConfirmAssertion is a paid mutator transaction binding the contract method 0x6096686d.
//
// Solidity: function fastConfirmAssertion(bytes32 assertionHash, bytes32 parentAssertionHash, ((bytes32[2],uint64[2]),uint8,bytes32) confirmState, bytes32 inboxAcc) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) FastConfirmAssertion(assertionHash [32]byte, parentAssertionHash [32]byte, confirmState AssertionState, inboxAcc [32]byte) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.FastConfirmAssertion(&_RollupUserLogicTransitional.TransactOpts, assertionHash, parentAssertionHash, confirmState, inboxAcc)
}

// FastConfirmAssertion is a paid mutator transaction binding the contract method 0x6096686d.
//
// Solidity: function fastConfirmAssertion(bytes32 assertionHash, bytes32 parentAssertionHash, ((bytes32[2],uint64[2]),uint8,bytes32) confirmState, bytes32 inboxAcc) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactorSession) FastConfirmAssertion(assertionHash [32]byte, parentAssertionHash [32]byte, confirmState AssertionState, inboxAcc [32]byte) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.FastConfirmAssertion(&_RollupUserLogicTransitional.TransactOpts, assertionHash, parentAssertionHash, confirmState, inboxAcc)
}

// FastConfirmNewAssertion6420fb9f is a paid mutator transaction binding the contract method 0x6420fb9f.
//
// Solidity: function fastConfirmNewAssertion(((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactor) FastConfirmNewAssertion6420fb9f(opts *bind.TransactOpts, assertion LegacyAssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.contract.Transact(opts, "fastConfirmNewAssertion", assertion, expectedAssertionHash)
}

// FastConfirmNewAssertion6420fb9f is a paid mutator transaction binding the contract method 0x6420fb9f.
//
// Solidity: function fastConfirmNewAssertion(((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) FastConfirmNewAssertion6420fb9f(assertion LegacyAssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.FastConfirmNewAssertion6420fb9f(&_RollupUserLogicTransitional.TransactOpts, assertion, expectedAssertionHash)
}

// FastConfirmNewAssertion6420fb9f is a paid mutator transaction binding the contract method 0x6420fb9f.
//
// Solidity: function fastConfirmNewAssertion(((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactorSession) FastConfirmNewAssertion6420fb9f(assertion LegacyAssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.FastConfirmNewAssertion6420fb9f(&_RollupUserLogicTransitional.TransactOpts, assertion, expectedAssertionHash)
}

// FastConfirmNewAssertion67d1ec09 is a paid mutator transaction binding the contract method 0x67d1ec09.
//
// Solidity: function fastConfirmNewAssertion(((bytes32,bytes32,(bytes32,uint256,address,uint64,bytes32)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactor) FastConfirmNewAssertion67d1ec09(opts *bind.TransactOpts, assertion AssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.contract.Transact(opts, "fastConfirmNewAssertion0", assertion, expectedAssertionHash)
}

// FastConfirmNewAssertion67d1ec09 is a paid mutator transaction binding the contract method 0x67d1ec09.
//
// Solidity: function fastConfirmNewAssertion(((bytes32,bytes32,(bytes32,uint256,address,uint64,bytes32)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) FastConfirmNewAssertion67d1ec09(assertion AssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.FastConfirmNewAssertion67d1ec09(&_RollupUserLogicTransitional.TransactOpts, assertion, expectedAssertionHash)
}

// FastConfirmNewAssertion67d1ec09 is a paid mutator transaction binding the contract method 0x67d1ec09.
//
// Solidity: function fastConfirmNewAssertion(((bytes32,bytes32,(bytes32,uint256,address,uint64,bytes32)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactorSession) FastConfirmNewAssertion67d1ec09(assertion AssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.FastConfirmNewAssertion67d1ec09(&_RollupUserLogicTransitional.TransactOpts, assertion, expectedAssertionHash)
}

// NewStake is a paid mutator transaction binding the contract method 0x68129b14.
//
// Solidity: function newStake(uint256 tokenAmount, address _withdrawalAddress) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactor) NewStake(opts *bind.TransactOpts, tokenAmount *big.Int, _withdrawalAddress common.Address) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.contract.Transact(opts, "newStake", tokenAmount, _withdrawalAddress)
}

// NewStake is a paid mutator transaction binding the contract method 0x68129b14.
//
// Solidity: function newStake(uint256 tokenAmount, address _withdrawalAddress) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) NewStake(tokenAmount *big.Int, _withdrawalAddress common.Address) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.NewStake(&_RollupUserLogicTransitional.TransactOpts, tokenAmount, _withdrawalAddress)
}

// NewStake is a paid mutator transaction binding the contract method 0x68129b14.
//
// Solidity: function newStake(uint256 tokenAmount, address _withdrawalAddress) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactorSession) NewStake(tokenAmount *big.Int, _withdrawalAddress common.Address) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.NewStake(&_RollupUserLogicTransitional.TransactOpts, tokenAmount, _withdrawalAddress)
}

// NewStakeOnNewAssertion0c247774 is a paid mutator transaction binding the contract method 0x0c247774.
//
// Solidity: function newStakeOnNewAssertion(uint256 tokenAmount, ((bytes32,bytes32,(bytes32,uint256,address,uint64,bytes32)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactor) NewStakeOnNewAssertion0c247774(opts *bind.TransactOpts, tokenAmount *big.Int, assertion AssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.contract.Transact(opts, "newStakeOnNewAssertion", tokenAmount, assertion, expectedAssertionHash)
}

// NewStakeOnNewAssertion0c247774 is a paid mutator transaction binding the contract method 0x0c247774.
//
// Solidity: function newStakeOnNewAssertion(uint256 tokenAmount, ((bytes32,bytes32,(bytes32,uint256,address,uint64,bytes32)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) NewStakeOnNewAssertion0c247774(tokenAmount *big.Int, assertion AssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.NewStakeOnNewAssertion0c247774(&_RollupUserLogicTransitional.TransactOpts, tokenAmount, assertion, expectedAssertionHash)
}

// NewStakeOnNewAssertion0c247774 is a paid mutator transaction binding the contract method 0x0c247774.
//
// Solidity: function newStakeOnNewAssertion(uint256 tokenAmount, ((bytes32,bytes32,(bytes32,uint256,address,uint64,bytes32)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactorSession) NewStakeOnNewAssertion0c247774(tokenAmount *big.Int, assertion AssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.NewStakeOnNewAssertion0c247774(&_RollupUserLogicTransitional.TransactOpts, tokenAmount, assertion, expectedAssertionHash)
}

// NewStakeOnNewAssertion1b9d31cb is a paid mutator transaction binding the contract method 0x1b9d31cb.
//
// Solidity: function newStakeOnNewAssertion(uint256 tokenAmount, ((bytes32,bytes32,(bytes32,uint256,address,uint64,bytes32)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash, address _withdrawalAddress) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactor) NewStakeOnNewAssertion1b9d31cb(opts *bind.TransactOpts, tokenAmount *big.Int, assertion AssertionInputs, expectedAssertionHash [32]byte, _withdrawalAddress common.Address) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.contract.Transact(opts, "newStakeOnNewAssertion0", tokenAmount, assertion, expectedAssertionHash, _withdrawalAddress)
}

// NewStakeOnNewAssertion1b9d31cb is a paid mutator transaction binding the contract method 0x1b9d31cb.
//
// Solidity: function newStakeOnNewAssertion(uint256 tokenAmount, ((bytes32,bytes32,(bytes32,uint256,address,uint64,bytes32)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash, address _withdrawalAddress) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) NewStakeOnNewAssertion1b9d31cb(tokenAmount *big.Int, assertion AssertionInputs, expectedAssertionHash [32]byte, _withdrawalAddress common.Address) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.NewStakeOnNewAssertion1b9d31cb(&_RollupUserLogicTransitional.TransactOpts, tokenAmount, assertion, expectedAssertionHash, _withdrawalAddress)
}

// NewStakeOnNewAssertion1b9d31cb is a paid mutator transaction binding the contract method 0x1b9d31cb.
//
// Solidity: function newStakeOnNewAssertion(uint256 tokenAmount, ((bytes32,bytes32,(bytes32,uint256,address,uint64,bytes32)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash, address _withdrawalAddress) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactorSession) NewStakeOnNewAssertion1b9d31cb(tokenAmount *big.Int, assertion AssertionInputs, expectedAssertionHash [32]byte, _withdrawalAddress common.Address) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.NewStakeOnNewAssertion1b9d31cb(&_RollupUserLogicTransitional.TransactOpts, tokenAmount, assertion, expectedAssertionHash, _withdrawalAddress)
}

// NewStakeOnNewAssertion50f32f68 is a paid mutator transaction binding the contract method 0x50f32f68.
//
// Solidity: function newStakeOnNewAssertion(uint256 tokenAmount, ((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash, address _withdrawalAddress) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactor) NewStakeOnNewAssertion50f32f68(opts *bind.TransactOpts, tokenAmount *big.Int, assertion LegacyAssertionInputs, expectedAssertionHash [32]byte, _withdrawalAddress common.Address) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.contract.Transact(opts, "newStakeOnNewAssertion1", tokenAmount, assertion, expectedAssertionHash, _withdrawalAddress)
}

// NewStakeOnNewAssertion50f32f68 is a paid mutator transaction binding the contract method 0x50f32f68.
//
// Solidity: function newStakeOnNewAssertion(uint256 tokenAmount, ((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash, address _withdrawalAddress) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) NewStakeOnNewAssertion50f32f68(tokenAmount *big.Int, assertion LegacyAssertionInputs, expectedAssertionHash [32]byte, _withdrawalAddress common.Address) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.NewStakeOnNewAssertion50f32f68(&_RollupUserLogicTransitional.TransactOpts, tokenAmount, assertion, expectedAssertionHash, _withdrawalAddress)
}

// NewStakeOnNewAssertion50f32f68 is a paid mutator transaction binding the contract method 0x50f32f68.
//
// Solidity: function newStakeOnNewAssertion(uint256 tokenAmount, ((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash, address _withdrawalAddress) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactorSession) NewStakeOnNewAssertion50f32f68(tokenAmount *big.Int, assertion LegacyAssertionInputs, expectedAssertionHash [32]byte, _withdrawalAddress common.Address) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.NewStakeOnNewAssertion50f32f68(&_RollupUserLogicTransitional.TransactOpts, tokenAmount, assertion, expectedAssertionHash, _withdrawalAddress)
}

// NewStakeOnNewAssertion7300201c is a paid mutator transaction binding the contract method 0x7300201c.
//
// Solidity: function newStakeOnNewAssertion(uint256 tokenAmount, ((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactor) NewStakeOnNewAssertion7300201c(opts *bind.TransactOpts, tokenAmount *big.Int, assertion LegacyAssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.contract.Transact(opts, "newStakeOnNewAssertion2", tokenAmount, assertion, expectedAssertionHash)
}

// NewStakeOnNewAssertion7300201c is a paid mutator transaction binding the contract method 0x7300201c.
//
// Solidity: function newStakeOnNewAssertion(uint256 tokenAmount, ((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) NewStakeOnNewAssertion7300201c(tokenAmount *big.Int, assertion LegacyAssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.NewStakeOnNewAssertion7300201c(&_RollupUserLogicTransitional.TransactOpts, tokenAmount, assertion, expectedAssertionHash)
}

// NewStakeOnNewAssertion7300201c is a paid mutator transaction binding the contract method 0x7300201c.
//
// Solidity: function newStakeOnNewAssertion(uint256 tokenAmount, ((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactorSession) NewStakeOnNewAssertion7300201c(tokenAmount *big.Int, assertion LegacyAssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.NewStakeOnNewAssertion7300201c(&_RollupUserLogicTransitional.TransactOpts, tokenAmount, assertion, expectedAssertionHash)
}

// ReduceDeposit is a paid mutator transaction binding the contract method 0x1e83d30f.
//
// Solidity: function reduceDeposit(uint256 target) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactor) ReduceDeposit(opts *bind.TransactOpts, target *big.Int) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.contract.Transact(opts, "reduceDeposit", target)
}

// ReduceDeposit is a paid mutator transaction binding the contract method 0x1e83d30f.
//
// Solidity: function reduceDeposit(uint256 target) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) ReduceDeposit(target *big.Int) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.ReduceDeposit(&_RollupUserLogicTransitional.TransactOpts, target)
}

// ReduceDeposit is a paid mutator transaction binding the contract method 0x1e83d30f.
//
// Solidity: function reduceDeposit(uint256 target) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactorSession) ReduceDeposit(target *big.Int) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.ReduceDeposit(&_RollupUserLogicTransitional.TransactOpts, target)
}

// RemoveWhitelistAfterFork is a paid mutator transaction binding the contract method 0xc2c2e68e.
//
// Solidity: function removeWhitelistAfterFork() returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactor) RemoveWhitelistAfterFork(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.contract.Transact(opts, "removeWhitelistAfterFork")
}

// RemoveWhitelistAfterFork is a paid mutator transaction binding the contract method 0xc2c2e68e.
//
// Solidity: function removeWhitelistAfterFork() returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) RemoveWhitelistAfterFork() (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.RemoveWhitelistAfterFork(&_RollupUserLogicTransitional.TransactOpts)
}

// RemoveWhitelistAfterFork is a paid mutator transaction binding the contract method 0xc2c2e68e.
//
// Solidity: function removeWhitelistAfterFork() returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactorSession) RemoveWhitelistAfterFork() (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.RemoveWhitelistAfterFork(&_RollupUserLogicTransitional.TransactOpts)
}

// RemoveWhitelistAfterValidatorAfk is a paid mutator transaction binding the contract method 0x18baaab9.
//
// Solidity: function removeWhitelistAfterValidatorAfk() returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactor) RemoveWhitelistAfterValidatorAfk(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.contract.Transact(opts, "removeWhitelistAfterValidatorAfk")
}

// RemoveWhitelistAfterValidatorAfk is a paid mutator transaction binding the contract method 0x18baaab9.
//
// Solidity: function removeWhitelistAfterValidatorAfk() returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) RemoveWhitelistAfterValidatorAfk() (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.RemoveWhitelistAfterValidatorAfk(&_RollupUserLogicTransitional.TransactOpts)
}

// RemoveWhitelistAfterValidatorAfk is a paid mutator transaction binding the contract method 0x18baaab9.
//
// Solidity: function removeWhitelistAfterValidatorAfk() returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactorSession) RemoveWhitelistAfterValidatorAfk() (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.RemoveWhitelistAfterValidatorAfk(&_RollupUserLogicTransitional.TransactOpts)
}

// ReturnOldDeposit is a paid mutator transaction binding the contract method 0x57ef4ab9.
//
// Solidity: function returnOldDeposit() returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactor) ReturnOldDeposit(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.contract.Transact(opts, "returnOldDeposit")
}

// ReturnOldDeposit is a paid mutator transaction binding the contract method 0x57ef4ab9.
//
// Solidity: function returnOldDeposit() returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) ReturnOldDeposit() (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.ReturnOldDeposit(&_RollupUserLogicTransitional.TransactOpts)
}

// ReturnOldDeposit is a paid mutator transaction binding the contract method 0x57ef4ab9.
//
// Solidity: function returnOldDeposit() returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactorSession) ReturnOldDeposit() (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.ReturnOldDeposit(&_RollupUserLogicTransitional.TransactOpts)
}

// ReturnOldDepositFor is a paid mutator transaction binding the contract method 0x588c7a16.
//
// Solidity: function returnOldDepositFor(address stakerAddress) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactor) ReturnOldDepositFor(opts *bind.TransactOpts, stakerAddress common.Address) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.contract.Transact(opts, "returnOldDepositFor", stakerAddress)
}

// ReturnOldDepositFor is a paid mutator transaction binding the contract method 0x588c7a16.
//
// Solidity: function returnOldDepositFor(address stakerAddress) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) ReturnOldDepositFor(stakerAddress common.Address) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.ReturnOldDepositFor(&_RollupUserLogicTransitional.TransactOpts, stakerAddress)
}

// ReturnOldDepositFor is a paid mutator transaction binding the contract method 0x588c7a16.
//
// Solidity: function returnOldDepositFor(address stakerAddress) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactorSession) ReturnOldDepositFor(stakerAddress common.Address) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.ReturnOldDepositFor(&_RollupUserLogicTransitional.TransactOpts, stakerAddress)
}

// StakeOnNewAssertion3b86de19 is a paid mutator transaction binding the contract method 0x3b86de19.
//
// Solidity: function stakeOnNewAssertion(((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactor) StakeOnNewAssertion3b86de19(opts *bind.TransactOpts, assertion LegacyAssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.contract.Transact(opts, "stakeOnNewAssertion", assertion, expectedAssertionHash)
}

// StakeOnNewAssertion3b86de19 is a paid mutator transaction binding the contract method 0x3b86de19.
//
// Solidity: function stakeOnNewAssertion(((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) StakeOnNewAssertion3b86de19(assertion LegacyAssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.StakeOnNewAssertion3b86de19(&_RollupUserLogicTransitional.TransactOpts, assertion, expectedAssertionHash)
}

// StakeOnNewAssertion3b86de19 is a paid mutator transaction binding the contract method 0x3b86de19.
//
// Solidity: function stakeOnNewAssertion(((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactorSession) StakeOnNewAssertion3b86de19(assertion LegacyAssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.StakeOnNewAssertion3b86de19(&_RollupUserLogicTransitional.TransactOpts, assertion, expectedAssertionHash)
}

// StakeOnNewAssertiond8558778 is a paid mutator transaction binding the contract method 0xd8558778.
//
// Solidity: function stakeOnNewAssertion(((bytes32,bytes32,(bytes32,uint256,address,uint64,bytes32)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactor) StakeOnNewAssertiond8558778(opts *bind.TransactOpts, assertion AssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.contract.Transact(opts, "stakeOnNewAssertion0", assertion, expectedAssertionHash)
}

// StakeOnNewAssertiond8558778 is a paid mutator transaction binding the contract method 0xd8558778.
//
// Solidity: function stakeOnNewAssertion(((bytes32,bytes32,(bytes32,uint256,address,uint64,bytes32)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) StakeOnNewAssertiond8558778(assertion AssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.StakeOnNewAssertiond8558778(&_RollupUserLogicTransitional.TransactOpts, assertion, expectedAssertionHash)
}

// StakeOnNewAssertiond8558778 is a paid mutator transaction binding the contract method 0xd8558778.
//
// Solidity: function stakeOnNewAssertion(((bytes32,bytes32,(bytes32,uint256,address,uint64,bytes32)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 expectedAssertionHash) returns()
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactorSession) StakeOnNewAssertiond8558778(assertion AssertionInputs, expectedAssertionHash [32]byte) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.StakeOnNewAssertiond8558778(&_RollupUserLogicTransitional.TransactOpts, assertion, expectedAssertionHash)
}

// WithdrawStakerFunds is a paid mutator transaction binding the contract method 0x61373919.
//
// Solidity: function withdrawStakerFunds() returns(uint256)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactor) WithdrawStakerFunds(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _RollupUserLogicTransitional.contract.Transact(opts, "withdrawStakerFunds")
}

// WithdrawStakerFunds is a paid mutator transaction binding the contract method 0x61373919.
//
// Solidity: function withdrawStakerFunds() returns(uint256)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalSession) WithdrawStakerFunds() (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.WithdrawStakerFunds(&_RollupUserLogicTransitional.TransactOpts)
}

// WithdrawStakerFunds is a paid mutator transaction binding the contract method 0x61373919.
//
// Solidity: function withdrawStakerFunds() returns(uint256)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalTransactorSession) WithdrawStakerFunds() (*types.Transaction, error) {
	return _RollupUserLogicTransitional.Contract.WithdrawStakerFunds(&_RollupUserLogicTransitional.TransactOpts)
}

// RollupUserLogicTransitionalAdminChangedIterator is returned from FilterAdminChanged and is used to iterate over the raw logs and unpacked data for AdminChanged events raised by the RollupUserLogicTransitional contract.
type RollupUserLogicTransitionalAdminChangedIterator struct {
	Event *RollupUserLogicTransitionalAdminChanged // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupUserLogicTransitionalAdminChangedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupUserLogicTransitionalAdminChanged)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupUserLogicTransitionalAdminChanged)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupUserLogicTransitionalAdminChangedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupUserLogicTransitionalAdminChangedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupUserLogicTransitionalAdminChanged represents a AdminChanged event raised by the RollupUserLogicTransitional contract.
type RollupUserLogicTransitionalAdminChanged struct {
	PreviousAdmin common.Address
	NewAdmin      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterAdminChanged is a free log retrieval operation binding the contract event 0x7e644d79422f17c01e4894b5f4f588d331ebfa28653d42ae832dc59e38c9798f.
//
// Solidity: event AdminChanged(address previousAdmin, address newAdmin)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) FilterAdminChanged(opts *bind.FilterOpts) (*RollupUserLogicTransitionalAdminChangedIterator, error) {

	logs, sub, err := _RollupUserLogicTransitional.contract.FilterLogs(opts, "AdminChanged")
	if err != nil {
		return nil, err
	}
	return &RollupUserLogicTransitionalAdminChangedIterator{contract: _RollupUserLogicTransitional.contract, event: "AdminChanged", logs: logs, sub: sub}, nil
}

// WatchAdminChanged is a free log subscription operation binding the contract event 0x7e644d79422f17c01e4894b5f4f588d331ebfa28653d42ae832dc59e38c9798f.
//
// Solidity: event AdminChanged(address previousAdmin, address newAdmin)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) WatchAdminChanged(opts *bind.WatchOpts, sink chan<- *RollupUserLogicTransitionalAdminChanged) (event.Subscription, error) {

	logs, sub, err := _RollupUserLogicTransitional.contract.WatchLogs(opts, "AdminChanged")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupUserLogicTransitionalAdminChanged)
				if err := _RollupUserLogicTransitional.contract.UnpackLog(event, "AdminChanged", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseAdminChanged is a log parse operation binding the contract event 0x7e644d79422f17c01e4894b5f4f588d331ebfa28653d42ae832dc59e38c9798f.
//
// Solidity: event AdminChanged(address previousAdmin, address newAdmin)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) ParseAdminChanged(log types.Log) (*RollupUserLogicTransitionalAdminChanged, error) {
	event := new(RollupUserLogicTransitionalAdminChanged)
	if err := _RollupUserLogicTransitional.contract.UnpackLog(event, "AdminChanged", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupUserLogicTransitionalAssertionConfirmedIterator is returned from FilterAssertionConfirmed and is used to iterate over the raw logs and unpacked data for AssertionConfirmed events raised by the RollupUserLogicTransitional contract.
type RollupUserLogicTransitionalAssertionConfirmedIterator struct {
	Event *RollupUserLogicTransitionalAssertionConfirmed // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupUserLogicTransitionalAssertionConfirmedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupUserLogicTransitionalAssertionConfirmed)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupUserLogicTransitionalAssertionConfirmed)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupUserLogicTransitionalAssertionConfirmedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupUserLogicTransitionalAssertionConfirmedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupUserLogicTransitionalAssertionConfirmed represents a AssertionConfirmed event raised by the RollupUserLogicTransitional contract.
type RollupUserLogicTransitionalAssertionConfirmed struct {
	AssertionHash [32]byte
	BlockHash     [32]byte
	SendRoot      [32]byte
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterAssertionConfirmed is a free log retrieval operation binding the contract event 0xfc42829b29c259a7370ab56c8f69fce23b5f351a9ce151da453281993ec0090c.
//
// Solidity: event AssertionConfirmed(bytes32 indexed assertionHash, bytes32 blockHash, bytes32 sendRoot)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) FilterAssertionConfirmed(opts *bind.FilterOpts, assertionHash [][32]byte) (*RollupUserLogicTransitionalAssertionConfirmedIterator, error) {

	var assertionHashRule []interface{}
	for _, assertionHashItem := range assertionHash {
		assertionHashRule = append(assertionHashRule, assertionHashItem)
	}

	logs, sub, err := _RollupUserLogicTransitional.contract.FilterLogs(opts, "AssertionConfirmed", assertionHashRule)
	if err != nil {
		return nil, err
	}
	return &RollupUserLogicTransitionalAssertionConfirmedIterator{contract: _RollupUserLogicTransitional.contract, event: "AssertionConfirmed", logs: logs, sub: sub}, nil
}

// WatchAssertionConfirmed is a free log subscription operation binding the contract event 0xfc42829b29c259a7370ab56c8f69fce23b5f351a9ce151da453281993ec0090c.
//
// Solidity: event AssertionConfirmed(bytes32 indexed assertionHash, bytes32 blockHash, bytes32 sendRoot)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) WatchAssertionConfirmed(opts *bind.WatchOpts, sink chan<- *RollupUserLogicTransitionalAssertionConfirmed, assertionHash [][32]byte) (event.Subscription, error) {

	var assertionHashRule []interface{}
	for _, assertionHashItem := range assertionHash {
		assertionHashRule = append(assertionHashRule, assertionHashItem)
	}

	logs, sub, err := _RollupUserLogicTransitional.contract.WatchLogs(opts, "AssertionConfirmed", assertionHashRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupUserLogicTransitionalAssertionConfirmed)
				if err := _RollupUserLogicTransitional.contract.UnpackLog(event, "AssertionConfirmed", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseAssertionConfirmed is a log parse operation binding the contract event 0xfc42829b29c259a7370ab56c8f69fce23b5f351a9ce151da453281993ec0090c.
//
// Solidity: event AssertionConfirmed(bytes32 indexed assertionHash, bytes32 blockHash, bytes32 sendRoot)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) ParseAssertionConfirmed(log types.Log) (*RollupUserLogicTransitionalAssertionConfirmed, error) {
	event := new(RollupUserLogicTransitionalAssertionConfirmed)
	if err := _RollupUserLogicTransitional.contract.UnpackLog(event, "AssertionConfirmed", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupUserLogicTransitionalAssertionCreatedIterator is returned from FilterAssertionCreated and is used to iterate over the raw logs and unpacked data for AssertionCreated events raised by the RollupUserLogicTransitional contract.
type RollupUserLogicTransitionalAssertionCreatedIterator struct {
	Event *RollupUserLogicTransitionalAssertionCreated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupUserLogicTransitionalAssertionCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupUserLogicTransitionalAssertionCreated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupUserLogicTransitionalAssertionCreated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupUserLogicTransitionalAssertionCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupUserLogicTransitionalAssertionCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupUserLogicTransitionalAssertionCreated represents a AssertionCreated event raised by the RollupUserLogicTransitional contract.
type RollupUserLogicTransitionalAssertionCreated struct {
	AssertionHash              [32]byte
	ParentAssertionHash        [32]byte
	Assertion                  LegacyAssertionInputs
	AfterInboxBatchAcc         [32]byte
	TargetParentChainBlockHash [32]byte
	WasmModuleRoot             [32]byte
	RequiredStake              *big.Int
	ChallengeManager           common.Address
	ConfirmPeriodBlocks        uint64
	Raw                        types.Log // Blockchain specific contextual infos
}

// FilterAssertionCreated is a free log retrieval operation binding the contract event 0xb59d3830618879267e8336eefb56e7a24ea84e444d5472721e556ee7ec6729ec.
//
// Solidity: event AssertionCreated(bytes32 indexed assertionHash, bytes32 indexed parentAssertionHash, ((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 afterInboxBatchAcc, bytes32 targetParentChainBlockHash, bytes32 wasmModuleRoot, uint256 requiredStake, address challengeManager, uint64 confirmPeriodBlocks)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) FilterAssertionCreated(opts *bind.FilterOpts, assertionHash [][32]byte, parentAssertionHash [][32]byte) (*RollupUserLogicTransitionalAssertionCreatedIterator, error) {

	var assertionHashRule []interface{}
	for _, assertionHashItem := range assertionHash {
		assertionHashRule = append(assertionHashRule, assertionHashItem)
	}
	var parentAssertionHashRule []interface{}
	for _, parentAssertionHashItem := range parentAssertionHash {
		parentAssertionHashRule = append(parentAssertionHashRule, parentAssertionHashItem)
	}

	logs, sub, err := _RollupUserLogicTransitional.contract.FilterLogs(opts, "AssertionCreated", assertionHashRule, parentAssertionHashRule)
	if err != nil {
		return nil, err
	}
	return &RollupUserLogicTransitionalAssertionCreatedIterator{contract: _RollupUserLogicTransitional.contract, event: "AssertionCreated", logs: logs, sub: sub}, nil
}

// WatchAssertionCreated is a free log subscription operation binding the contract event 0xb59d3830618879267e8336eefb56e7a24ea84e444d5472721e556ee7ec6729ec.
//
// Solidity: event AssertionCreated(bytes32 indexed assertionHash, bytes32 indexed parentAssertionHash, ((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 afterInboxBatchAcc, bytes32 targetParentChainBlockHash, bytes32 wasmModuleRoot, uint256 requiredStake, address challengeManager, uint64 confirmPeriodBlocks)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) WatchAssertionCreated(opts *bind.WatchOpts, sink chan<- *RollupUserLogicTransitionalAssertionCreated, assertionHash [][32]byte, parentAssertionHash [][32]byte) (event.Subscription, error) {

	var assertionHashRule []interface{}
	for _, assertionHashItem := range assertionHash {
		assertionHashRule = append(assertionHashRule, assertionHashItem)
	}
	var parentAssertionHashRule []interface{}
	for _, parentAssertionHashItem := range parentAssertionHash {
		parentAssertionHashRule = append(parentAssertionHashRule, parentAssertionHashItem)
	}

	logs, sub, err := _RollupUserLogicTransitional.contract.WatchLogs(opts, "AssertionCreated", assertionHashRule, parentAssertionHashRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupUserLogicTransitionalAssertionCreated)
				if err := _RollupUserLogicTransitional.contract.UnpackLog(event, "AssertionCreated", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseAssertionCreated is a log parse operation binding the contract event 0xb59d3830618879267e8336eefb56e7a24ea84e444d5472721e556ee7ec6729ec.
//
// Solidity: event AssertionCreated(bytes32 indexed assertionHash, bytes32 indexed parentAssertionHash, ((bytes32,bytes32,(bytes32,uint256,address,uint64,uint64)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 afterInboxBatchAcc, bytes32 targetParentChainBlockHash, bytes32 wasmModuleRoot, uint256 requiredStake, address challengeManager, uint64 confirmPeriodBlocks)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) ParseAssertionCreated(log types.Log) (*RollupUserLogicTransitionalAssertionCreated, error) {
	event := new(RollupUserLogicTransitionalAssertionCreated)
	if err := _RollupUserLogicTransitional.contract.UnpackLog(event, "AssertionCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupUserLogicTransitionalAssertionCreated0Iterator is returned from FilterAssertionCreated0 and is used to iterate over the raw logs and unpacked data for AssertionCreated0 events raised by the RollupUserLogicTransitional contract.
type RollupUserLogicTransitionalAssertionCreated0Iterator struct {
	Event *RollupUserLogicTransitionalAssertionCreated0 // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupUserLogicTransitionalAssertionCreated0Iterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupUserLogicTransitionalAssertionCreated0)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupUserLogicTransitionalAssertionCreated0)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupUserLogicTransitionalAssertionCreated0Iterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupUserLogicTransitionalAssertionCreated0Iterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupUserLogicTransitionalAssertionCreated0 represents a AssertionCreated0 event raised by the RollupUserLogicTransitional contract.
type RollupUserLogicTransitionalAssertionCreated0 struct {
	AssertionHash              [32]byte
	ParentAssertionHash        [32]byte
	Assertion                  AssertionInputs
	AfterInboxBatchAcc         [32]byte
	TargetParentChainBlockHash [32]byte
	WasmModuleRoot             [32]byte
	RequiredStake              *big.Int
	ChallengeManager           common.Address
	ConfirmPeriodBlocks        uint64
	Raw                        types.Log // Blockchain specific contextual infos
}

// FilterAssertionCreated0 is a free log retrieval operation binding the contract event 0x696f7b9b169d9a1fff13668d9a4797e1db36c4adbb654ae44068c489081ecf2d.
//
// Solidity: event AssertionCreated(bytes32 indexed assertionHash, bytes32 indexed parentAssertionHash, ((bytes32,bytes32,(bytes32,uint256,address,uint64,bytes32)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 afterInboxBatchAcc, bytes32 targetParentChainBlockHash, bytes32 wasmModuleRoot, uint256 requiredStake, address challengeManager, uint64 confirmPeriodBlocks)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) FilterAssertionCreated0(opts *bind.FilterOpts, assertionHash [][32]byte, parentAssertionHash [][32]byte) (*RollupUserLogicTransitionalAssertionCreated0Iterator, error) {

	var assertionHashRule []interface{}
	for _, assertionHashItem := range assertionHash {
		assertionHashRule = append(assertionHashRule, assertionHashItem)
	}
	var parentAssertionHashRule []interface{}
	for _, parentAssertionHashItem := range parentAssertionHash {
		parentAssertionHashRule = append(parentAssertionHashRule, parentAssertionHashItem)
	}

	logs, sub, err := _RollupUserLogicTransitional.contract.FilterLogs(opts, "AssertionCreated0", assertionHashRule, parentAssertionHashRule)
	if err != nil {
		return nil, err
	}
	return &RollupUserLogicTransitionalAssertionCreated0Iterator{contract: _RollupUserLogicTransitional.contract, event: "AssertionCreated0", logs: logs, sub: sub}, nil
}

// WatchAssertionCreated0 is a free log subscription operation binding the contract event 0x696f7b9b169d9a1fff13668d9a4797e1db36c4adbb654ae44068c489081ecf2d.
//
// Solidity: event AssertionCreated(bytes32 indexed assertionHash, bytes32 indexed parentAssertionHash, ((bytes32,bytes32,(bytes32,uint256,address,uint64,bytes32)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 afterInboxBatchAcc, bytes32 targetParentChainBlockHash, bytes32 wasmModuleRoot, uint256 requiredStake, address challengeManager, uint64 confirmPeriodBlocks)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) WatchAssertionCreated0(opts *bind.WatchOpts, sink chan<- *RollupUserLogicTransitionalAssertionCreated0, assertionHash [][32]byte, parentAssertionHash [][32]byte) (event.Subscription, error) {

	var assertionHashRule []interface{}
	for _, assertionHashItem := range assertionHash {
		assertionHashRule = append(assertionHashRule, assertionHashItem)
	}
	var parentAssertionHashRule []interface{}
	for _, parentAssertionHashItem := range parentAssertionHash {
		parentAssertionHashRule = append(parentAssertionHashRule, parentAssertionHashItem)
	}

	logs, sub, err := _RollupUserLogicTransitional.contract.WatchLogs(opts, "AssertionCreated0", assertionHashRule, parentAssertionHashRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupUserLogicTransitionalAssertionCreated0)
				if err := _RollupUserLogicTransitional.contract.UnpackLog(event, "AssertionCreated0", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseAssertionCreated0 is a log parse operation binding the contract event 0x696f7b9b169d9a1fff13668d9a4797e1db36c4adbb654ae44068c489081ecf2d.
//
// Solidity: event AssertionCreated(bytes32 indexed assertionHash, bytes32 indexed parentAssertionHash, ((bytes32,bytes32,(bytes32,uint256,address,uint64,bytes32)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertion, bytes32 afterInboxBatchAcc, bytes32 targetParentChainBlockHash, bytes32 wasmModuleRoot, uint256 requiredStake, address challengeManager, uint64 confirmPeriodBlocks)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) ParseAssertionCreated0(log types.Log) (*RollupUserLogicTransitionalAssertionCreated0, error) {
	event := new(RollupUserLogicTransitionalAssertionCreated0)
	if err := _RollupUserLogicTransitional.contract.UnpackLog(event, "AssertionCreated0", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupUserLogicTransitionalBeaconUpgradedIterator is returned from FilterBeaconUpgraded and is used to iterate over the raw logs and unpacked data for BeaconUpgraded events raised by the RollupUserLogicTransitional contract.
type RollupUserLogicTransitionalBeaconUpgradedIterator struct {
	Event *RollupUserLogicTransitionalBeaconUpgraded // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupUserLogicTransitionalBeaconUpgradedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupUserLogicTransitionalBeaconUpgraded)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupUserLogicTransitionalBeaconUpgraded)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupUserLogicTransitionalBeaconUpgradedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupUserLogicTransitionalBeaconUpgradedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupUserLogicTransitionalBeaconUpgraded represents a BeaconUpgraded event raised by the RollupUserLogicTransitional contract.
type RollupUserLogicTransitionalBeaconUpgraded struct {
	Beacon common.Address
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterBeaconUpgraded is a free log retrieval operation binding the contract event 0x1cf3b03a6cf19fa2baba4df148e9dcabedea7f8a5c07840e207e5c089be95d3e.
//
// Solidity: event BeaconUpgraded(address indexed beacon)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) FilterBeaconUpgraded(opts *bind.FilterOpts, beacon []common.Address) (*RollupUserLogicTransitionalBeaconUpgradedIterator, error) {

	var beaconRule []interface{}
	for _, beaconItem := range beacon {
		beaconRule = append(beaconRule, beaconItem)
	}

	logs, sub, err := _RollupUserLogicTransitional.contract.FilterLogs(opts, "BeaconUpgraded", beaconRule)
	if err != nil {
		return nil, err
	}
	return &RollupUserLogicTransitionalBeaconUpgradedIterator{contract: _RollupUserLogicTransitional.contract, event: "BeaconUpgraded", logs: logs, sub: sub}, nil
}

// WatchBeaconUpgraded is a free log subscription operation binding the contract event 0x1cf3b03a6cf19fa2baba4df148e9dcabedea7f8a5c07840e207e5c089be95d3e.
//
// Solidity: event BeaconUpgraded(address indexed beacon)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) WatchBeaconUpgraded(opts *bind.WatchOpts, sink chan<- *RollupUserLogicTransitionalBeaconUpgraded, beacon []common.Address) (event.Subscription, error) {

	var beaconRule []interface{}
	for _, beaconItem := range beacon {
		beaconRule = append(beaconRule, beaconItem)
	}

	logs, sub, err := _RollupUserLogicTransitional.contract.WatchLogs(opts, "BeaconUpgraded", beaconRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupUserLogicTransitionalBeaconUpgraded)
				if err := _RollupUserLogicTransitional.contract.UnpackLog(event, "BeaconUpgraded", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseBeaconUpgraded is a log parse operation binding the contract event 0x1cf3b03a6cf19fa2baba4df148e9dcabedea7f8a5c07840e207e5c089be95d3e.
//
// Solidity: event BeaconUpgraded(address indexed beacon)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) ParseBeaconUpgraded(log types.Log) (*RollupUserLogicTransitionalBeaconUpgraded, error) {
	event := new(RollupUserLogicTransitionalBeaconUpgraded)
	if err := _RollupUserLogicTransitional.contract.UnpackLog(event, "BeaconUpgraded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupUserLogicTransitionalInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the RollupUserLogicTransitional contract.
type RollupUserLogicTransitionalInitializedIterator struct {
	Event *RollupUserLogicTransitionalInitialized // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupUserLogicTransitionalInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupUserLogicTransitionalInitialized)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupUserLogicTransitionalInitialized)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupUserLogicTransitionalInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupUserLogicTransitionalInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupUserLogicTransitionalInitialized represents a Initialized event raised by the RollupUserLogicTransitional contract.
type RollupUserLogicTransitionalInitialized struct {
	Version uint8
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) FilterInitialized(opts *bind.FilterOpts) (*RollupUserLogicTransitionalInitializedIterator, error) {

	logs, sub, err := _RollupUserLogicTransitional.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &RollupUserLogicTransitionalInitializedIterator{contract: _RollupUserLogicTransitional.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *RollupUserLogicTransitionalInitialized) (event.Subscription, error) {

	logs, sub, err := _RollupUserLogicTransitional.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupUserLogicTransitionalInitialized)
				if err := _RollupUserLogicTransitional.contract.UnpackLog(event, "Initialized", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseInitialized is a log parse operation binding the contract event 0x7f26b83ff96e1f2b6a682f133852f6798a09c465da95921460cefb3847402498.
//
// Solidity: event Initialized(uint8 version)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) ParseInitialized(log types.Log) (*RollupUserLogicTransitionalInitialized, error) {
	event := new(RollupUserLogicTransitionalInitialized)
	if err := _RollupUserLogicTransitional.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupUserLogicTransitionalPausedIterator is returned from FilterPaused and is used to iterate over the raw logs and unpacked data for Paused events raised by the RollupUserLogicTransitional contract.
type RollupUserLogicTransitionalPausedIterator struct {
	Event *RollupUserLogicTransitionalPaused // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupUserLogicTransitionalPausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupUserLogicTransitionalPaused)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupUserLogicTransitionalPaused)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupUserLogicTransitionalPausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupUserLogicTransitionalPausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupUserLogicTransitionalPaused represents a Paused event raised by the RollupUserLogicTransitional contract.
type RollupUserLogicTransitionalPaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterPaused is a free log retrieval operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) FilterPaused(opts *bind.FilterOpts) (*RollupUserLogicTransitionalPausedIterator, error) {

	logs, sub, err := _RollupUserLogicTransitional.contract.FilterLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return &RollupUserLogicTransitionalPausedIterator{contract: _RollupUserLogicTransitional.contract, event: "Paused", logs: logs, sub: sub}, nil
}

// WatchPaused is a free log subscription operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) WatchPaused(opts *bind.WatchOpts, sink chan<- *RollupUserLogicTransitionalPaused) (event.Subscription, error) {

	logs, sub, err := _RollupUserLogicTransitional.contract.WatchLogs(opts, "Paused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupUserLogicTransitionalPaused)
				if err := _RollupUserLogicTransitional.contract.UnpackLog(event, "Paused", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParsePaused is a log parse operation binding the contract event 0x62e78cea01bee320cd4e420270b5ea74000d11b0c9f74754ebdbfc544b05a258.
//
// Solidity: event Paused(address account)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) ParsePaused(log types.Log) (*RollupUserLogicTransitionalPaused, error) {
	event := new(RollupUserLogicTransitionalPaused)
	if err := _RollupUserLogicTransitional.contract.UnpackLog(event, "Paused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupUserLogicTransitionalRollupChallengeStartedIterator is returned from FilterRollupChallengeStarted and is used to iterate over the raw logs and unpacked data for RollupChallengeStarted events raised by the RollupUserLogicTransitional contract.
type RollupUserLogicTransitionalRollupChallengeStartedIterator struct {
	Event *RollupUserLogicTransitionalRollupChallengeStarted // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupUserLogicTransitionalRollupChallengeStartedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupUserLogicTransitionalRollupChallengeStarted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupUserLogicTransitionalRollupChallengeStarted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupUserLogicTransitionalRollupChallengeStartedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupUserLogicTransitionalRollupChallengeStartedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupUserLogicTransitionalRollupChallengeStarted represents a RollupChallengeStarted event raised by the RollupUserLogicTransitional contract.
type RollupUserLogicTransitionalRollupChallengeStarted struct {
	ChallengeIndex      uint64
	Asserter            common.Address
	Challenger          common.Address
	ChallengedAssertion uint64
	Raw                 types.Log // Blockchain specific contextual infos
}

// FilterRollupChallengeStarted is a free log retrieval operation binding the contract event 0x6db7dc2f507647d135035469b27aa79cea90582779d084a7821d6cd092cbd873.
//
// Solidity: event RollupChallengeStarted(uint64 indexed challengeIndex, address asserter, address challenger, uint64 challengedAssertion)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) FilterRollupChallengeStarted(opts *bind.FilterOpts, challengeIndex []uint64) (*RollupUserLogicTransitionalRollupChallengeStartedIterator, error) {

	var challengeIndexRule []interface{}
	for _, challengeIndexItem := range challengeIndex {
		challengeIndexRule = append(challengeIndexRule, challengeIndexItem)
	}

	logs, sub, err := _RollupUserLogicTransitional.contract.FilterLogs(opts, "RollupChallengeStarted", challengeIndexRule)
	if err != nil {
		return nil, err
	}
	return &RollupUserLogicTransitionalRollupChallengeStartedIterator{contract: _RollupUserLogicTransitional.contract, event: "RollupChallengeStarted", logs: logs, sub: sub}, nil
}

// WatchRollupChallengeStarted is a free log subscription operation binding the contract event 0x6db7dc2f507647d135035469b27aa79cea90582779d084a7821d6cd092cbd873.
//
// Solidity: event RollupChallengeStarted(uint64 indexed challengeIndex, address asserter, address challenger, uint64 challengedAssertion)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) WatchRollupChallengeStarted(opts *bind.WatchOpts, sink chan<- *RollupUserLogicTransitionalRollupChallengeStarted, challengeIndex []uint64) (event.Subscription, error) {

	var challengeIndexRule []interface{}
	for _, challengeIndexItem := range challengeIndex {
		challengeIndexRule = append(challengeIndexRule, challengeIndexItem)
	}

	logs, sub, err := _RollupUserLogicTransitional.contract.WatchLogs(opts, "RollupChallengeStarted", challengeIndexRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupUserLogicTransitionalRollupChallengeStarted)
				if err := _RollupUserLogicTransitional.contract.UnpackLog(event, "RollupChallengeStarted", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRollupChallengeStarted is a log parse operation binding the contract event 0x6db7dc2f507647d135035469b27aa79cea90582779d084a7821d6cd092cbd873.
//
// Solidity: event RollupChallengeStarted(uint64 indexed challengeIndex, address asserter, address challenger, uint64 challengedAssertion)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) ParseRollupChallengeStarted(log types.Log) (*RollupUserLogicTransitionalRollupChallengeStarted, error) {
	event := new(RollupUserLogicTransitionalRollupChallengeStarted)
	if err := _RollupUserLogicTransitional.contract.UnpackLog(event, "RollupChallengeStarted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupUserLogicTransitionalRollupInitializedIterator is returned from FilterRollupInitialized and is used to iterate over the raw logs and unpacked data for RollupInitialized events raised by the RollupUserLogicTransitional contract.
type RollupUserLogicTransitionalRollupInitializedIterator struct {
	Event *RollupUserLogicTransitionalRollupInitialized // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupUserLogicTransitionalRollupInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupUserLogicTransitionalRollupInitialized)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupUserLogicTransitionalRollupInitialized)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupUserLogicTransitionalRollupInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupUserLogicTransitionalRollupInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupUserLogicTransitionalRollupInitialized represents a RollupInitialized event raised by the RollupUserLogicTransitional contract.
type RollupUserLogicTransitionalRollupInitialized struct {
	MachineHash [32]byte
	ChainId     *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterRollupInitialized is a free log retrieval operation binding the contract event 0xfc1b83c11d99d08a938e0b82a0bd45f822f71ff5abf23f999c93c4533d752464.
//
// Solidity: event RollupInitialized(bytes32 machineHash, uint256 chainId)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) FilterRollupInitialized(opts *bind.FilterOpts) (*RollupUserLogicTransitionalRollupInitializedIterator, error) {

	logs, sub, err := _RollupUserLogicTransitional.contract.FilterLogs(opts, "RollupInitialized")
	if err != nil {
		return nil, err
	}
	return &RollupUserLogicTransitionalRollupInitializedIterator{contract: _RollupUserLogicTransitional.contract, event: "RollupInitialized", logs: logs, sub: sub}, nil
}

// WatchRollupInitialized is a free log subscription operation binding the contract event 0xfc1b83c11d99d08a938e0b82a0bd45f822f71ff5abf23f999c93c4533d752464.
//
// Solidity: event RollupInitialized(bytes32 machineHash, uint256 chainId)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) WatchRollupInitialized(opts *bind.WatchOpts, sink chan<- *RollupUserLogicTransitionalRollupInitialized) (event.Subscription, error) {

	logs, sub, err := _RollupUserLogicTransitional.contract.WatchLogs(opts, "RollupInitialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupUserLogicTransitionalRollupInitialized)
				if err := _RollupUserLogicTransitional.contract.UnpackLog(event, "RollupInitialized", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRollupInitialized is a log parse operation binding the contract event 0xfc1b83c11d99d08a938e0b82a0bd45f822f71ff5abf23f999c93c4533d752464.
//
// Solidity: event RollupInitialized(bytes32 machineHash, uint256 chainId)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) ParseRollupInitialized(log types.Log) (*RollupUserLogicTransitionalRollupInitialized, error) {
	event := new(RollupUserLogicTransitionalRollupInitialized)
	if err := _RollupUserLogicTransitional.contract.UnpackLog(event, "RollupInitialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupUserLogicTransitionalUnpausedIterator is returned from FilterUnpaused and is used to iterate over the raw logs and unpacked data for Unpaused events raised by the RollupUserLogicTransitional contract.
type RollupUserLogicTransitionalUnpausedIterator struct {
	Event *RollupUserLogicTransitionalUnpaused // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupUserLogicTransitionalUnpausedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupUserLogicTransitionalUnpaused)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupUserLogicTransitionalUnpaused)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupUserLogicTransitionalUnpausedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupUserLogicTransitionalUnpausedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupUserLogicTransitionalUnpaused represents a Unpaused event raised by the RollupUserLogicTransitional contract.
type RollupUserLogicTransitionalUnpaused struct {
	Account common.Address
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterUnpaused is a free log retrieval operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) FilterUnpaused(opts *bind.FilterOpts) (*RollupUserLogicTransitionalUnpausedIterator, error) {

	logs, sub, err := _RollupUserLogicTransitional.contract.FilterLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return &RollupUserLogicTransitionalUnpausedIterator{contract: _RollupUserLogicTransitional.contract, event: "Unpaused", logs: logs, sub: sub}, nil
}

// WatchUnpaused is a free log subscription operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) WatchUnpaused(opts *bind.WatchOpts, sink chan<- *RollupUserLogicTransitionalUnpaused) (event.Subscription, error) {

	logs, sub, err := _RollupUserLogicTransitional.contract.WatchLogs(opts, "Unpaused")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupUserLogicTransitionalUnpaused)
				if err := _RollupUserLogicTransitional.contract.UnpackLog(event, "Unpaused", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUnpaused is a log parse operation binding the contract event 0x5db9ee0a495bf2e6ff9c91a7834c1ba4fdd244a5e8aa4e537bd38aeae4b073aa.
//
// Solidity: event Unpaused(address account)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) ParseUnpaused(log types.Log) (*RollupUserLogicTransitionalUnpaused, error) {
	event := new(RollupUserLogicTransitionalUnpaused)
	if err := _RollupUserLogicTransitional.contract.UnpackLog(event, "Unpaused", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupUserLogicTransitionalUpgradedIterator is returned from FilterUpgraded and is used to iterate over the raw logs and unpacked data for Upgraded events raised by the RollupUserLogicTransitional contract.
type RollupUserLogicTransitionalUpgradedIterator struct {
	Event *RollupUserLogicTransitionalUpgraded // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupUserLogicTransitionalUpgradedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupUserLogicTransitionalUpgraded)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupUserLogicTransitionalUpgraded)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupUserLogicTransitionalUpgradedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupUserLogicTransitionalUpgradedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupUserLogicTransitionalUpgraded represents a Upgraded event raised by the RollupUserLogicTransitional contract.
type RollupUserLogicTransitionalUpgraded struct {
	Implementation common.Address
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterUpgraded is a free log retrieval operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) FilterUpgraded(opts *bind.FilterOpts, implementation []common.Address) (*RollupUserLogicTransitionalUpgradedIterator, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _RollupUserLogicTransitional.contract.FilterLogs(opts, "Upgraded", implementationRule)
	if err != nil {
		return nil, err
	}
	return &RollupUserLogicTransitionalUpgradedIterator{contract: _RollupUserLogicTransitional.contract, event: "Upgraded", logs: logs, sub: sub}, nil
}

// WatchUpgraded is a free log subscription operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) WatchUpgraded(opts *bind.WatchOpts, sink chan<- *RollupUserLogicTransitionalUpgraded, implementation []common.Address) (event.Subscription, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _RollupUserLogicTransitional.contract.WatchLogs(opts, "Upgraded", implementationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupUserLogicTransitionalUpgraded)
				if err := _RollupUserLogicTransitional.contract.UnpackLog(event, "Upgraded", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUpgraded is a log parse operation binding the contract event 0xbc7cd75a20ee27fd9adebab32041f755214dbc6bffa90cc0225b39da2e5c2d3b.
//
// Solidity: event Upgraded(address indexed implementation)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) ParseUpgraded(log types.Log) (*RollupUserLogicTransitionalUpgraded, error) {
	event := new(RollupUserLogicTransitionalUpgraded)
	if err := _RollupUserLogicTransitional.contract.UnpackLog(event, "Upgraded", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupUserLogicTransitionalUpgradedSecondaryIterator is returned from FilterUpgradedSecondary and is used to iterate over the raw logs and unpacked data for UpgradedSecondary events raised by the RollupUserLogicTransitional contract.
type RollupUserLogicTransitionalUpgradedSecondaryIterator struct {
	Event *RollupUserLogicTransitionalUpgradedSecondary // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupUserLogicTransitionalUpgradedSecondaryIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupUserLogicTransitionalUpgradedSecondary)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupUserLogicTransitionalUpgradedSecondary)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupUserLogicTransitionalUpgradedSecondaryIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupUserLogicTransitionalUpgradedSecondaryIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupUserLogicTransitionalUpgradedSecondary represents a UpgradedSecondary event raised by the RollupUserLogicTransitional contract.
type RollupUserLogicTransitionalUpgradedSecondary struct {
	Implementation common.Address
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterUpgradedSecondary is a free log retrieval operation binding the contract event 0xf7eed2a7fabbf1bec8d55ed5e785cc76622376dde5df4ff15470551e030b8134.
//
// Solidity: event UpgradedSecondary(address indexed implementation)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) FilterUpgradedSecondary(opts *bind.FilterOpts, implementation []common.Address) (*RollupUserLogicTransitionalUpgradedSecondaryIterator, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _RollupUserLogicTransitional.contract.FilterLogs(opts, "UpgradedSecondary", implementationRule)
	if err != nil {
		return nil, err
	}
	return &RollupUserLogicTransitionalUpgradedSecondaryIterator{contract: _RollupUserLogicTransitional.contract, event: "UpgradedSecondary", logs: logs, sub: sub}, nil
}

// WatchUpgradedSecondary is a free log subscription operation binding the contract event 0xf7eed2a7fabbf1bec8d55ed5e785cc76622376dde5df4ff15470551e030b8134.
//
// Solidity: event UpgradedSecondary(address indexed implementation)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) WatchUpgradedSecondary(opts *bind.WatchOpts, sink chan<- *RollupUserLogicTransitionalUpgradedSecondary, implementation []common.Address) (event.Subscription, error) {

	var implementationRule []interface{}
	for _, implementationItem := range implementation {
		implementationRule = append(implementationRule, implementationItem)
	}

	logs, sub, err := _RollupUserLogicTransitional.contract.WatchLogs(opts, "UpgradedSecondary", implementationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupUserLogicTransitionalUpgradedSecondary)
				if err := _RollupUserLogicTransitional.contract.UnpackLog(event, "UpgradedSecondary", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUpgradedSecondary is a log parse operation binding the contract event 0xf7eed2a7fabbf1bec8d55ed5e785cc76622376dde5df4ff15470551e030b8134.
//
// Solidity: event UpgradedSecondary(address indexed implementation)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) ParseUpgradedSecondary(log types.Log) (*RollupUserLogicTransitionalUpgradedSecondary, error) {
	event := new(RollupUserLogicTransitionalUpgradedSecondary)
	if err := _RollupUserLogicTransitional.contract.UnpackLog(event, "UpgradedSecondary", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupUserLogicTransitionalUserStakeUpdatedIterator is returned from FilterUserStakeUpdated and is used to iterate over the raw logs and unpacked data for UserStakeUpdated events raised by the RollupUserLogicTransitional contract.
type RollupUserLogicTransitionalUserStakeUpdatedIterator struct {
	Event *RollupUserLogicTransitionalUserStakeUpdated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupUserLogicTransitionalUserStakeUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupUserLogicTransitionalUserStakeUpdated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupUserLogicTransitionalUserStakeUpdated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupUserLogicTransitionalUserStakeUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupUserLogicTransitionalUserStakeUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupUserLogicTransitionalUserStakeUpdated represents a UserStakeUpdated event raised by the RollupUserLogicTransitional contract.
type RollupUserLogicTransitionalUserStakeUpdated struct {
	User              common.Address
	WithdrawalAddress common.Address
	InitialBalance    *big.Int
	FinalBalance      *big.Int
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterUserStakeUpdated is a free log retrieval operation binding the contract event 0xd957cf2340073335d256f72a9ef89cf1a43c31143341a6a53575ef33e987beb8.
//
// Solidity: event UserStakeUpdated(address indexed user, address indexed withdrawalAddress, uint256 initialBalance, uint256 finalBalance)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) FilterUserStakeUpdated(opts *bind.FilterOpts, user []common.Address, withdrawalAddress []common.Address) (*RollupUserLogicTransitionalUserStakeUpdatedIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}
	var withdrawalAddressRule []interface{}
	for _, withdrawalAddressItem := range withdrawalAddress {
		withdrawalAddressRule = append(withdrawalAddressRule, withdrawalAddressItem)
	}

	logs, sub, err := _RollupUserLogicTransitional.contract.FilterLogs(opts, "UserStakeUpdated", userRule, withdrawalAddressRule)
	if err != nil {
		return nil, err
	}
	return &RollupUserLogicTransitionalUserStakeUpdatedIterator{contract: _RollupUserLogicTransitional.contract, event: "UserStakeUpdated", logs: logs, sub: sub}, nil
}

// WatchUserStakeUpdated is a free log subscription operation binding the contract event 0xd957cf2340073335d256f72a9ef89cf1a43c31143341a6a53575ef33e987beb8.
//
// Solidity: event UserStakeUpdated(address indexed user, address indexed withdrawalAddress, uint256 initialBalance, uint256 finalBalance)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) WatchUserStakeUpdated(opts *bind.WatchOpts, sink chan<- *RollupUserLogicTransitionalUserStakeUpdated, user []common.Address, withdrawalAddress []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}
	var withdrawalAddressRule []interface{}
	for _, withdrawalAddressItem := range withdrawalAddress {
		withdrawalAddressRule = append(withdrawalAddressRule, withdrawalAddressItem)
	}

	logs, sub, err := _RollupUserLogicTransitional.contract.WatchLogs(opts, "UserStakeUpdated", userRule, withdrawalAddressRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupUserLogicTransitionalUserStakeUpdated)
				if err := _RollupUserLogicTransitional.contract.UnpackLog(event, "UserStakeUpdated", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUserStakeUpdated is a log parse operation binding the contract event 0xd957cf2340073335d256f72a9ef89cf1a43c31143341a6a53575ef33e987beb8.
//
// Solidity: event UserStakeUpdated(address indexed user, address indexed withdrawalAddress, uint256 initialBalance, uint256 finalBalance)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) ParseUserStakeUpdated(log types.Log) (*RollupUserLogicTransitionalUserStakeUpdated, error) {
	event := new(RollupUserLogicTransitionalUserStakeUpdated)
	if err := _RollupUserLogicTransitional.contract.UnpackLog(event, "UserStakeUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// RollupUserLogicTransitionalUserWithdrawableFundsUpdatedIterator is returned from FilterUserWithdrawableFundsUpdated and is used to iterate over the raw logs and unpacked data for UserWithdrawableFundsUpdated events raised by the RollupUserLogicTransitional contract.
type RollupUserLogicTransitionalUserWithdrawableFundsUpdatedIterator struct {
	Event *RollupUserLogicTransitionalUserWithdrawableFundsUpdated // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *RollupUserLogicTransitionalUserWithdrawableFundsUpdatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(RollupUserLogicTransitionalUserWithdrawableFundsUpdated)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(RollupUserLogicTransitionalUserWithdrawableFundsUpdated)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *RollupUserLogicTransitionalUserWithdrawableFundsUpdatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *RollupUserLogicTransitionalUserWithdrawableFundsUpdatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// RollupUserLogicTransitionalUserWithdrawableFundsUpdated represents a UserWithdrawableFundsUpdated event raised by the RollupUserLogicTransitional contract.
type RollupUserLogicTransitionalUserWithdrawableFundsUpdated struct {
	User           common.Address
	InitialBalance *big.Int
	FinalBalance   *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterUserWithdrawableFundsUpdated is a free log retrieval operation binding the contract event 0xa740af14c56e4e04a617b1de1eb20de73270decbaaead14f142aabf3038e5ae2.
//
// Solidity: event UserWithdrawableFundsUpdated(address indexed user, uint256 initialBalance, uint256 finalBalance)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) FilterUserWithdrawableFundsUpdated(opts *bind.FilterOpts, user []common.Address) (*RollupUserLogicTransitionalUserWithdrawableFundsUpdatedIterator, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _RollupUserLogicTransitional.contract.FilterLogs(opts, "UserWithdrawableFundsUpdated", userRule)
	if err != nil {
		return nil, err
	}
	return &RollupUserLogicTransitionalUserWithdrawableFundsUpdatedIterator{contract: _RollupUserLogicTransitional.contract, event: "UserWithdrawableFundsUpdated", logs: logs, sub: sub}, nil
}

// WatchUserWithdrawableFundsUpdated is a free log subscription operation binding the contract event 0xa740af14c56e4e04a617b1de1eb20de73270decbaaead14f142aabf3038e5ae2.
//
// Solidity: event UserWithdrawableFundsUpdated(address indexed user, uint256 initialBalance, uint256 finalBalance)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) WatchUserWithdrawableFundsUpdated(opts *bind.WatchOpts, sink chan<- *RollupUserLogicTransitionalUserWithdrawableFundsUpdated, user []common.Address) (event.Subscription, error) {

	var userRule []interface{}
	for _, userItem := range user {
		userRule = append(userRule, userItem)
	}

	logs, sub, err := _RollupUserLogicTransitional.contract.WatchLogs(opts, "UserWithdrawableFundsUpdated", userRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(RollupUserLogicTransitionalUserWithdrawableFundsUpdated)
				if err := _RollupUserLogicTransitional.contract.UnpackLog(event, "UserWithdrawableFundsUpdated", log); err != nil {
					// If the signature doesn't match, skip this log.
					if errors.Is(err, bind.ErrEventSignatureMismatch) {
						continue
					}
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseUserWithdrawableFundsUpdated is a log parse operation binding the contract event 0xa740af14c56e4e04a617b1de1eb20de73270decbaaead14f142aabf3038e5ae2.
//
// Solidity: event UserWithdrawableFundsUpdated(address indexed user, uint256 initialBalance, uint256 finalBalance)
func (_RollupUserLogicTransitional *RollupUserLogicTransitionalFilterer) ParseUserWithdrawableFundsUpdated(log types.Log) (*RollupUserLogicTransitionalUserWithdrawableFundsUpdated, error) {
	event := new(RollupUserLogicTransitionalUserWithdrawableFundsUpdated)
	if err := _RollupUserLogicTransitional.contract.UnpackLog(event, "UserWithdrawableFundsUpdated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
