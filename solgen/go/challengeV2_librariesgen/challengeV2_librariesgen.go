// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package challengeV2_librariesgen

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

// ArrayUtilsLibMetaData contains all meta data concerning the ArrayUtilsLib contract.
var ArrayUtilsLibMetaData = &bind.MetaData{
	ABI: "[]",
	Bin: "0x602d6037600b82828239805160001a607314602a57634e487b7160e01b600052600060045260246000fd5b30600052607381538281f3fe73000000000000000000000000000000000000000030146080604052600080fdfea164736f6c6343000811000a",
}

// ArrayUtilsLibABI is the input ABI used to generate the binding from.
// Deprecated: Use ArrayUtilsLibMetaData.ABI instead.
var ArrayUtilsLibABI = ArrayUtilsLibMetaData.ABI

// ArrayUtilsLibBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use ArrayUtilsLibMetaData.Bin instead.
var ArrayUtilsLibBin = ArrayUtilsLibMetaData.Bin

// DeployArrayUtilsLib deploys a new Ethereum contract, binding an instance of ArrayUtilsLib to it.
func DeployArrayUtilsLib(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *ArrayUtilsLib, error) {
	parsed, err := ArrayUtilsLibMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(ArrayUtilsLibBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &ArrayUtilsLib{ArrayUtilsLibCaller: ArrayUtilsLibCaller{contract: contract}, ArrayUtilsLibTransactor: ArrayUtilsLibTransactor{contract: contract}, ArrayUtilsLibFilterer: ArrayUtilsLibFilterer{contract: contract}}, nil
}

// ArrayUtilsLib is an auto generated Go binding around an Ethereum contract.
type ArrayUtilsLib struct {
	ArrayUtilsLibCaller     // Read-only binding to the contract
	ArrayUtilsLibTransactor // Write-only binding to the contract
	ArrayUtilsLibFilterer   // Log filterer for contract events
}

// ArrayUtilsLibCaller is an auto generated read-only Go binding around an Ethereum contract.
type ArrayUtilsLibCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ArrayUtilsLibTransactor is an auto generated write-only Go binding around an Ethereum contract.
type ArrayUtilsLibTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ArrayUtilsLibFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type ArrayUtilsLibFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ArrayUtilsLibSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type ArrayUtilsLibSession struct {
	Contract     *ArrayUtilsLib    // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// ArrayUtilsLibCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type ArrayUtilsLibCallerSession struct {
	Contract *ArrayUtilsLibCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts        // Call options to use throughout this session
}

// ArrayUtilsLibTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type ArrayUtilsLibTransactorSession struct {
	Contract     *ArrayUtilsLibTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts        // Transaction auth options to use throughout this session
}

// ArrayUtilsLibRaw is an auto generated low-level Go binding around an Ethereum contract.
type ArrayUtilsLibRaw struct {
	Contract *ArrayUtilsLib // Generic contract binding to access the raw methods on
}

// ArrayUtilsLibCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type ArrayUtilsLibCallerRaw struct {
	Contract *ArrayUtilsLibCaller // Generic read-only contract binding to access the raw methods on
}

// ArrayUtilsLibTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type ArrayUtilsLibTransactorRaw struct {
	Contract *ArrayUtilsLibTransactor // Generic write-only contract binding to access the raw methods on
}

// NewArrayUtilsLib creates a new instance of ArrayUtilsLib, bound to a specific deployed contract.
func NewArrayUtilsLib(address common.Address, backend bind.ContractBackend) (*ArrayUtilsLib, error) {
	contract, err := bindArrayUtilsLib(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &ArrayUtilsLib{ArrayUtilsLibCaller: ArrayUtilsLibCaller{contract: contract}, ArrayUtilsLibTransactor: ArrayUtilsLibTransactor{contract: contract}, ArrayUtilsLibFilterer: ArrayUtilsLibFilterer{contract: contract}}, nil
}

// NewArrayUtilsLibCaller creates a new read-only instance of ArrayUtilsLib, bound to a specific deployed contract.
func NewArrayUtilsLibCaller(address common.Address, caller bind.ContractCaller) (*ArrayUtilsLibCaller, error) {
	contract, err := bindArrayUtilsLib(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &ArrayUtilsLibCaller{contract: contract}, nil
}

// NewArrayUtilsLibTransactor creates a new write-only instance of ArrayUtilsLib, bound to a specific deployed contract.
func NewArrayUtilsLibTransactor(address common.Address, transactor bind.ContractTransactor) (*ArrayUtilsLibTransactor, error) {
	contract, err := bindArrayUtilsLib(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &ArrayUtilsLibTransactor{contract: contract}, nil
}

// NewArrayUtilsLibFilterer creates a new log filterer instance of ArrayUtilsLib, bound to a specific deployed contract.
func NewArrayUtilsLibFilterer(address common.Address, filterer bind.ContractFilterer) (*ArrayUtilsLibFilterer, error) {
	contract, err := bindArrayUtilsLib(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &ArrayUtilsLibFilterer{contract: contract}, nil
}

// bindArrayUtilsLib binds a generic wrapper to an already deployed contract.
func bindArrayUtilsLib(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := ArrayUtilsLibMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ArrayUtilsLib *ArrayUtilsLibRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ArrayUtilsLib.Contract.ArrayUtilsLibCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ArrayUtilsLib *ArrayUtilsLibRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ArrayUtilsLib.Contract.ArrayUtilsLibTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ArrayUtilsLib *ArrayUtilsLibRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ArrayUtilsLib.Contract.ArrayUtilsLibTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ArrayUtilsLib *ArrayUtilsLibCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ArrayUtilsLib.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ArrayUtilsLib *ArrayUtilsLibTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ArrayUtilsLib.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ArrayUtilsLib *ArrayUtilsLibTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ArrayUtilsLib.Contract.contract.Transact(opts, method, params...)
}

// ChallengeEdgeLibMetaData contains all meta data concerning the ChallengeEdgeLib contract.
var ChallengeEdgeLibMetaData = &bind.MetaData{
	ABI: "[]",
	Bin: "0x602d6037600b82828239805160001a607314602a57634e487b7160e01b600052600060045260246000fd5b30600052607381538281f3fe73000000000000000000000000000000000000000030146080604052600080fdfea164736f6c6343000811000a",
}

// ChallengeEdgeLibABI is the input ABI used to generate the binding from.
// Deprecated: Use ChallengeEdgeLibMetaData.ABI instead.
var ChallengeEdgeLibABI = ChallengeEdgeLibMetaData.ABI

// ChallengeEdgeLibBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use ChallengeEdgeLibMetaData.Bin instead.
var ChallengeEdgeLibBin = ChallengeEdgeLibMetaData.Bin

// DeployChallengeEdgeLib deploys a new Ethereum contract, binding an instance of ChallengeEdgeLib to it.
func DeployChallengeEdgeLib(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *ChallengeEdgeLib, error) {
	parsed, err := ChallengeEdgeLibMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(ChallengeEdgeLibBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &ChallengeEdgeLib{ChallengeEdgeLibCaller: ChallengeEdgeLibCaller{contract: contract}, ChallengeEdgeLibTransactor: ChallengeEdgeLibTransactor{contract: contract}, ChallengeEdgeLibFilterer: ChallengeEdgeLibFilterer{contract: contract}}, nil
}

// ChallengeEdgeLib is an auto generated Go binding around an Ethereum contract.
type ChallengeEdgeLib struct {
	ChallengeEdgeLibCaller     // Read-only binding to the contract
	ChallengeEdgeLibTransactor // Write-only binding to the contract
	ChallengeEdgeLibFilterer   // Log filterer for contract events
}

// ChallengeEdgeLibCaller is an auto generated read-only Go binding around an Ethereum contract.
type ChallengeEdgeLibCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ChallengeEdgeLibTransactor is an auto generated write-only Go binding around an Ethereum contract.
type ChallengeEdgeLibTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ChallengeEdgeLibFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type ChallengeEdgeLibFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ChallengeEdgeLibSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type ChallengeEdgeLibSession struct {
	Contract     *ChallengeEdgeLib // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// ChallengeEdgeLibCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type ChallengeEdgeLibCallerSession struct {
	Contract *ChallengeEdgeLibCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts           // Call options to use throughout this session
}

// ChallengeEdgeLibTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type ChallengeEdgeLibTransactorSession struct {
	Contract     *ChallengeEdgeLibTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts           // Transaction auth options to use throughout this session
}

// ChallengeEdgeLibRaw is an auto generated low-level Go binding around an Ethereum contract.
type ChallengeEdgeLibRaw struct {
	Contract *ChallengeEdgeLib // Generic contract binding to access the raw methods on
}

// ChallengeEdgeLibCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type ChallengeEdgeLibCallerRaw struct {
	Contract *ChallengeEdgeLibCaller // Generic read-only contract binding to access the raw methods on
}

// ChallengeEdgeLibTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type ChallengeEdgeLibTransactorRaw struct {
	Contract *ChallengeEdgeLibTransactor // Generic write-only contract binding to access the raw methods on
}

// NewChallengeEdgeLib creates a new instance of ChallengeEdgeLib, bound to a specific deployed contract.
func NewChallengeEdgeLib(address common.Address, backend bind.ContractBackend) (*ChallengeEdgeLib, error) {
	contract, err := bindChallengeEdgeLib(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &ChallengeEdgeLib{ChallengeEdgeLibCaller: ChallengeEdgeLibCaller{contract: contract}, ChallengeEdgeLibTransactor: ChallengeEdgeLibTransactor{contract: contract}, ChallengeEdgeLibFilterer: ChallengeEdgeLibFilterer{contract: contract}}, nil
}

// NewChallengeEdgeLibCaller creates a new read-only instance of ChallengeEdgeLib, bound to a specific deployed contract.
func NewChallengeEdgeLibCaller(address common.Address, caller bind.ContractCaller) (*ChallengeEdgeLibCaller, error) {
	contract, err := bindChallengeEdgeLib(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &ChallengeEdgeLibCaller{contract: contract}, nil
}

// NewChallengeEdgeLibTransactor creates a new write-only instance of ChallengeEdgeLib, bound to a specific deployed contract.
func NewChallengeEdgeLibTransactor(address common.Address, transactor bind.ContractTransactor) (*ChallengeEdgeLibTransactor, error) {
	contract, err := bindChallengeEdgeLib(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &ChallengeEdgeLibTransactor{contract: contract}, nil
}

// NewChallengeEdgeLibFilterer creates a new log filterer instance of ChallengeEdgeLib, bound to a specific deployed contract.
func NewChallengeEdgeLibFilterer(address common.Address, filterer bind.ContractFilterer) (*ChallengeEdgeLibFilterer, error) {
	contract, err := bindChallengeEdgeLib(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &ChallengeEdgeLibFilterer{contract: contract}, nil
}

// bindChallengeEdgeLib binds a generic wrapper to an already deployed contract.
func bindChallengeEdgeLib(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := ChallengeEdgeLibMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ChallengeEdgeLib *ChallengeEdgeLibRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ChallengeEdgeLib.Contract.ChallengeEdgeLibCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ChallengeEdgeLib *ChallengeEdgeLibRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ChallengeEdgeLib.Contract.ChallengeEdgeLibTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ChallengeEdgeLib *ChallengeEdgeLibRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ChallengeEdgeLib.Contract.ChallengeEdgeLibTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ChallengeEdgeLib *ChallengeEdgeLibCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ChallengeEdgeLib.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ChallengeEdgeLib *ChallengeEdgeLibTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ChallengeEdgeLib.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ChallengeEdgeLib *ChallengeEdgeLibTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ChallengeEdgeLib.Contract.contract.Transact(opts, method, params...)
}

// EdgeChallengeManagerLibMetaData contains all meta data concerning the EdgeChallengeManagerLib contract.
var EdgeChallengeManagerLibMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"UNRIVALED\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x609e610039600b82828239805160001a60731461002c57634e487b7160e01b600052600060045260246000fd5b30600052607381538281f3fe730000000000000000000000000000000000000000301460806040526004361060335760003560e01c80633de356c3146038575b600080fd5b607f6040517f554e524956414c4544000000000000000000000000000000000000000000000060208201526029016040516020818303038152906040528051906020012081565b60405190815260200160405180910390f3fea164736f6c6343000811000a",
}

// EdgeChallengeManagerLibABI is the input ABI used to generate the binding from.
// Deprecated: Use EdgeChallengeManagerLibMetaData.ABI instead.
var EdgeChallengeManagerLibABI = EdgeChallengeManagerLibMetaData.ABI

// EdgeChallengeManagerLibBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use EdgeChallengeManagerLibMetaData.Bin instead.
var EdgeChallengeManagerLibBin = EdgeChallengeManagerLibMetaData.Bin

// DeployEdgeChallengeManagerLib deploys a new Ethereum contract, binding an instance of EdgeChallengeManagerLib to it.
func DeployEdgeChallengeManagerLib(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *EdgeChallengeManagerLib, error) {
	parsed, err := EdgeChallengeManagerLibMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(EdgeChallengeManagerLibBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &EdgeChallengeManagerLib{EdgeChallengeManagerLibCaller: EdgeChallengeManagerLibCaller{contract: contract}, EdgeChallengeManagerLibTransactor: EdgeChallengeManagerLibTransactor{contract: contract}, EdgeChallengeManagerLibFilterer: EdgeChallengeManagerLibFilterer{contract: contract}}, nil
}

// EdgeChallengeManagerLib is an auto generated Go binding around an Ethereum contract.
type EdgeChallengeManagerLib struct {
	EdgeChallengeManagerLibCaller     // Read-only binding to the contract
	EdgeChallengeManagerLibTransactor // Write-only binding to the contract
	EdgeChallengeManagerLibFilterer   // Log filterer for contract events
}

// EdgeChallengeManagerLibCaller is an auto generated read-only Go binding around an Ethereum contract.
type EdgeChallengeManagerLibCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EdgeChallengeManagerLibTransactor is an auto generated write-only Go binding around an Ethereum contract.
type EdgeChallengeManagerLibTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EdgeChallengeManagerLibFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type EdgeChallengeManagerLibFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// EdgeChallengeManagerLibSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type EdgeChallengeManagerLibSession struct {
	Contract     *EdgeChallengeManagerLib // Generic contract binding to set the session for
	CallOpts     bind.CallOpts            // Call options to use throughout this session
	TransactOpts bind.TransactOpts        // Transaction auth options to use throughout this session
}

// EdgeChallengeManagerLibCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type EdgeChallengeManagerLibCallerSession struct {
	Contract *EdgeChallengeManagerLibCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                  // Call options to use throughout this session
}

// EdgeChallengeManagerLibTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type EdgeChallengeManagerLibTransactorSession struct {
	Contract     *EdgeChallengeManagerLibTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                  // Transaction auth options to use throughout this session
}

// EdgeChallengeManagerLibRaw is an auto generated low-level Go binding around an Ethereum contract.
type EdgeChallengeManagerLibRaw struct {
	Contract *EdgeChallengeManagerLib // Generic contract binding to access the raw methods on
}

// EdgeChallengeManagerLibCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type EdgeChallengeManagerLibCallerRaw struct {
	Contract *EdgeChallengeManagerLibCaller // Generic read-only contract binding to access the raw methods on
}

// EdgeChallengeManagerLibTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type EdgeChallengeManagerLibTransactorRaw struct {
	Contract *EdgeChallengeManagerLibTransactor // Generic write-only contract binding to access the raw methods on
}

// NewEdgeChallengeManagerLib creates a new instance of EdgeChallengeManagerLib, bound to a specific deployed contract.
func NewEdgeChallengeManagerLib(address common.Address, backend bind.ContractBackend) (*EdgeChallengeManagerLib, error) {
	contract, err := bindEdgeChallengeManagerLib(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &EdgeChallengeManagerLib{EdgeChallengeManagerLibCaller: EdgeChallengeManagerLibCaller{contract: contract}, EdgeChallengeManagerLibTransactor: EdgeChallengeManagerLibTransactor{contract: contract}, EdgeChallengeManagerLibFilterer: EdgeChallengeManagerLibFilterer{contract: contract}}, nil
}

// NewEdgeChallengeManagerLibCaller creates a new read-only instance of EdgeChallengeManagerLib, bound to a specific deployed contract.
func NewEdgeChallengeManagerLibCaller(address common.Address, caller bind.ContractCaller) (*EdgeChallengeManagerLibCaller, error) {
	contract, err := bindEdgeChallengeManagerLib(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &EdgeChallengeManagerLibCaller{contract: contract}, nil
}

// NewEdgeChallengeManagerLibTransactor creates a new write-only instance of EdgeChallengeManagerLib, bound to a specific deployed contract.
func NewEdgeChallengeManagerLibTransactor(address common.Address, transactor bind.ContractTransactor) (*EdgeChallengeManagerLibTransactor, error) {
	contract, err := bindEdgeChallengeManagerLib(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &EdgeChallengeManagerLibTransactor{contract: contract}, nil
}

// NewEdgeChallengeManagerLibFilterer creates a new log filterer instance of EdgeChallengeManagerLib, bound to a specific deployed contract.
func NewEdgeChallengeManagerLibFilterer(address common.Address, filterer bind.ContractFilterer) (*EdgeChallengeManagerLibFilterer, error) {
	contract, err := bindEdgeChallengeManagerLib(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &EdgeChallengeManagerLibFilterer{contract: contract}, nil
}

// bindEdgeChallengeManagerLib binds a generic wrapper to an already deployed contract.
func bindEdgeChallengeManagerLib(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := EdgeChallengeManagerLibMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_EdgeChallengeManagerLib *EdgeChallengeManagerLibRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _EdgeChallengeManagerLib.Contract.EdgeChallengeManagerLibCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_EdgeChallengeManagerLib *EdgeChallengeManagerLibRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _EdgeChallengeManagerLib.Contract.EdgeChallengeManagerLibTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_EdgeChallengeManagerLib *EdgeChallengeManagerLibRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _EdgeChallengeManagerLib.Contract.EdgeChallengeManagerLibTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_EdgeChallengeManagerLib *EdgeChallengeManagerLibCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _EdgeChallengeManagerLib.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_EdgeChallengeManagerLib *EdgeChallengeManagerLibTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _EdgeChallengeManagerLib.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_EdgeChallengeManagerLib *EdgeChallengeManagerLibTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _EdgeChallengeManagerLib.Contract.contract.Transact(opts, method, params...)
}

// UNRIVALED is a free data retrieval call binding the contract method 0x3de356c3.
//
// Solidity: function UNRIVALED() view returns(bytes32)
func (_EdgeChallengeManagerLib *EdgeChallengeManagerLibCaller) UNRIVALED(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _EdgeChallengeManagerLib.contract.Call(opts, &out, "UNRIVALED")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// UNRIVALED is a free data retrieval call binding the contract method 0x3de356c3.
//
// Solidity: function UNRIVALED() view returns(bytes32)
func (_EdgeChallengeManagerLib *EdgeChallengeManagerLibSession) UNRIVALED() ([32]byte, error) {
	return _EdgeChallengeManagerLib.Contract.UNRIVALED(&_EdgeChallengeManagerLib.CallOpts)
}

// UNRIVALED is a free data retrieval call binding the contract method 0x3de356c3.
//
// Solidity: function UNRIVALED() view returns(bytes32)
func (_EdgeChallengeManagerLib *EdgeChallengeManagerLibCallerSession) UNRIVALED() ([32]byte, error) {
	return _EdgeChallengeManagerLib.Contract.UNRIVALED(&_EdgeChallengeManagerLib.CallOpts)
}

// MerkleTreeAccumulatorLibMetaData contains all meta data concerning the MerkleTreeAccumulatorLib contract.
var MerkleTreeAccumulatorLibMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"MAX_LEVEL\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x605e610038600b82828239805160001a607314602b57634e487b7160e01b600052600060045260246000fd5b30600052607381538281f3fe730000000000000000000000000000000000000000301460806040526004361060335760003560e01c8063a49062d4146038575b600080fd5b603f604081565b60405190815260200160405180910390f3fea164736f6c6343000811000a",
}

// MerkleTreeAccumulatorLibABI is the input ABI used to generate the binding from.
// Deprecated: Use MerkleTreeAccumulatorLibMetaData.ABI instead.
var MerkleTreeAccumulatorLibABI = MerkleTreeAccumulatorLibMetaData.ABI

// MerkleTreeAccumulatorLibBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use MerkleTreeAccumulatorLibMetaData.Bin instead.
var MerkleTreeAccumulatorLibBin = MerkleTreeAccumulatorLibMetaData.Bin

// DeployMerkleTreeAccumulatorLib deploys a new Ethereum contract, binding an instance of MerkleTreeAccumulatorLib to it.
func DeployMerkleTreeAccumulatorLib(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *MerkleTreeAccumulatorLib, error) {
	parsed, err := MerkleTreeAccumulatorLibMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(MerkleTreeAccumulatorLibBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &MerkleTreeAccumulatorLib{MerkleTreeAccumulatorLibCaller: MerkleTreeAccumulatorLibCaller{contract: contract}, MerkleTreeAccumulatorLibTransactor: MerkleTreeAccumulatorLibTransactor{contract: contract}, MerkleTreeAccumulatorLibFilterer: MerkleTreeAccumulatorLibFilterer{contract: contract}}, nil
}

// MerkleTreeAccumulatorLib is an auto generated Go binding around an Ethereum contract.
type MerkleTreeAccumulatorLib struct {
	MerkleTreeAccumulatorLibCaller     // Read-only binding to the contract
	MerkleTreeAccumulatorLibTransactor // Write-only binding to the contract
	MerkleTreeAccumulatorLibFilterer   // Log filterer for contract events
}

// MerkleTreeAccumulatorLibCaller is an auto generated read-only Go binding around an Ethereum contract.
type MerkleTreeAccumulatorLibCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MerkleTreeAccumulatorLibTransactor is an auto generated write-only Go binding around an Ethereum contract.
type MerkleTreeAccumulatorLibTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MerkleTreeAccumulatorLibFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type MerkleTreeAccumulatorLibFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MerkleTreeAccumulatorLibSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type MerkleTreeAccumulatorLibSession struct {
	Contract     *MerkleTreeAccumulatorLib // Generic contract binding to set the session for
	CallOpts     bind.CallOpts             // Call options to use throughout this session
	TransactOpts bind.TransactOpts         // Transaction auth options to use throughout this session
}

// MerkleTreeAccumulatorLibCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type MerkleTreeAccumulatorLibCallerSession struct {
	Contract *MerkleTreeAccumulatorLibCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                   // Call options to use throughout this session
}

// MerkleTreeAccumulatorLibTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type MerkleTreeAccumulatorLibTransactorSession struct {
	Contract     *MerkleTreeAccumulatorLibTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                   // Transaction auth options to use throughout this session
}

// MerkleTreeAccumulatorLibRaw is an auto generated low-level Go binding around an Ethereum contract.
type MerkleTreeAccumulatorLibRaw struct {
	Contract *MerkleTreeAccumulatorLib // Generic contract binding to access the raw methods on
}

// MerkleTreeAccumulatorLibCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type MerkleTreeAccumulatorLibCallerRaw struct {
	Contract *MerkleTreeAccumulatorLibCaller // Generic read-only contract binding to access the raw methods on
}

// MerkleTreeAccumulatorLibTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type MerkleTreeAccumulatorLibTransactorRaw struct {
	Contract *MerkleTreeAccumulatorLibTransactor // Generic write-only contract binding to access the raw methods on
}

// NewMerkleTreeAccumulatorLib creates a new instance of MerkleTreeAccumulatorLib, bound to a specific deployed contract.
func NewMerkleTreeAccumulatorLib(address common.Address, backend bind.ContractBackend) (*MerkleTreeAccumulatorLib, error) {
	contract, err := bindMerkleTreeAccumulatorLib(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &MerkleTreeAccumulatorLib{MerkleTreeAccumulatorLibCaller: MerkleTreeAccumulatorLibCaller{contract: contract}, MerkleTreeAccumulatorLibTransactor: MerkleTreeAccumulatorLibTransactor{contract: contract}, MerkleTreeAccumulatorLibFilterer: MerkleTreeAccumulatorLibFilterer{contract: contract}}, nil
}

// NewMerkleTreeAccumulatorLibCaller creates a new read-only instance of MerkleTreeAccumulatorLib, bound to a specific deployed contract.
func NewMerkleTreeAccumulatorLibCaller(address common.Address, caller bind.ContractCaller) (*MerkleTreeAccumulatorLibCaller, error) {
	contract, err := bindMerkleTreeAccumulatorLib(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &MerkleTreeAccumulatorLibCaller{contract: contract}, nil
}

// NewMerkleTreeAccumulatorLibTransactor creates a new write-only instance of MerkleTreeAccumulatorLib, bound to a specific deployed contract.
func NewMerkleTreeAccumulatorLibTransactor(address common.Address, transactor bind.ContractTransactor) (*MerkleTreeAccumulatorLibTransactor, error) {
	contract, err := bindMerkleTreeAccumulatorLib(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &MerkleTreeAccumulatorLibTransactor{contract: contract}, nil
}

// NewMerkleTreeAccumulatorLibFilterer creates a new log filterer instance of MerkleTreeAccumulatorLib, bound to a specific deployed contract.
func NewMerkleTreeAccumulatorLibFilterer(address common.Address, filterer bind.ContractFilterer) (*MerkleTreeAccumulatorLibFilterer, error) {
	contract, err := bindMerkleTreeAccumulatorLib(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &MerkleTreeAccumulatorLibFilterer{contract: contract}, nil
}

// bindMerkleTreeAccumulatorLib binds a generic wrapper to an already deployed contract.
func bindMerkleTreeAccumulatorLib(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := MerkleTreeAccumulatorLibMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MerkleTreeAccumulatorLib *MerkleTreeAccumulatorLibRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MerkleTreeAccumulatorLib.Contract.MerkleTreeAccumulatorLibCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MerkleTreeAccumulatorLib *MerkleTreeAccumulatorLibRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MerkleTreeAccumulatorLib.Contract.MerkleTreeAccumulatorLibTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MerkleTreeAccumulatorLib *MerkleTreeAccumulatorLibRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MerkleTreeAccumulatorLib.Contract.MerkleTreeAccumulatorLibTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_MerkleTreeAccumulatorLib *MerkleTreeAccumulatorLibCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _MerkleTreeAccumulatorLib.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_MerkleTreeAccumulatorLib *MerkleTreeAccumulatorLibTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _MerkleTreeAccumulatorLib.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_MerkleTreeAccumulatorLib *MerkleTreeAccumulatorLibTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _MerkleTreeAccumulatorLib.Contract.contract.Transact(opts, method, params...)
}

// MAXLEVEL is a free data retrieval call binding the contract method 0xa49062d4.
//
// Solidity: function MAX_LEVEL() view returns(uint256)
func (_MerkleTreeAccumulatorLib *MerkleTreeAccumulatorLibCaller) MAXLEVEL(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _MerkleTreeAccumulatorLib.contract.Call(opts, &out, "MAX_LEVEL")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MAXLEVEL is a free data retrieval call binding the contract method 0xa49062d4.
//
// Solidity: function MAX_LEVEL() view returns(uint256)
func (_MerkleTreeAccumulatorLib *MerkleTreeAccumulatorLibSession) MAXLEVEL() (*big.Int, error) {
	return _MerkleTreeAccumulatorLib.Contract.MAXLEVEL(&_MerkleTreeAccumulatorLib.CallOpts)
}

// MAXLEVEL is a free data retrieval call binding the contract method 0xa49062d4.
//
// Solidity: function MAX_LEVEL() view returns(uint256)
func (_MerkleTreeAccumulatorLib *MerkleTreeAccumulatorLibCallerSession) MAXLEVEL() (*big.Int, error) {
	return _MerkleTreeAccumulatorLib.Contract.MAXLEVEL(&_MerkleTreeAccumulatorLib.CallOpts)
}

// UintUtilsLibMetaData contains all meta data concerning the UintUtilsLib contract.
var UintUtilsLibMetaData = &bind.MetaData{
	ABI: "[]",
	Bin: "0x602d6037600b82828239805160001a607314602a57634e487b7160e01b600052600060045260246000fd5b30600052607381538281f3fe73000000000000000000000000000000000000000030146080604052600080fdfea164736f6c6343000811000a",
}

// UintUtilsLibABI is the input ABI used to generate the binding from.
// Deprecated: Use UintUtilsLibMetaData.ABI instead.
var UintUtilsLibABI = UintUtilsLibMetaData.ABI

// UintUtilsLibBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use UintUtilsLibMetaData.Bin instead.
var UintUtilsLibBin = UintUtilsLibMetaData.Bin

// DeployUintUtilsLib deploys a new Ethereum contract, binding an instance of UintUtilsLib to it.
func DeployUintUtilsLib(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *UintUtilsLib, error) {
	parsed, err := UintUtilsLibMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(UintUtilsLibBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &UintUtilsLib{UintUtilsLibCaller: UintUtilsLibCaller{contract: contract}, UintUtilsLibTransactor: UintUtilsLibTransactor{contract: contract}, UintUtilsLibFilterer: UintUtilsLibFilterer{contract: contract}}, nil
}

// UintUtilsLib is an auto generated Go binding around an Ethereum contract.
type UintUtilsLib struct {
	UintUtilsLibCaller     // Read-only binding to the contract
	UintUtilsLibTransactor // Write-only binding to the contract
	UintUtilsLibFilterer   // Log filterer for contract events
}

// UintUtilsLibCaller is an auto generated read-only Go binding around an Ethereum contract.
type UintUtilsLibCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// UintUtilsLibTransactor is an auto generated write-only Go binding around an Ethereum contract.
type UintUtilsLibTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// UintUtilsLibFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type UintUtilsLibFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// UintUtilsLibSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type UintUtilsLibSession struct {
	Contract     *UintUtilsLib     // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// UintUtilsLibCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type UintUtilsLibCallerSession struct {
	Contract *UintUtilsLibCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts       // Call options to use throughout this session
}

// UintUtilsLibTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type UintUtilsLibTransactorSession struct {
	Contract     *UintUtilsLibTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts       // Transaction auth options to use throughout this session
}

// UintUtilsLibRaw is an auto generated low-level Go binding around an Ethereum contract.
type UintUtilsLibRaw struct {
	Contract *UintUtilsLib // Generic contract binding to access the raw methods on
}

// UintUtilsLibCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type UintUtilsLibCallerRaw struct {
	Contract *UintUtilsLibCaller // Generic read-only contract binding to access the raw methods on
}

// UintUtilsLibTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type UintUtilsLibTransactorRaw struct {
	Contract *UintUtilsLibTransactor // Generic write-only contract binding to access the raw methods on
}

// NewUintUtilsLib creates a new instance of UintUtilsLib, bound to a specific deployed contract.
func NewUintUtilsLib(address common.Address, backend bind.ContractBackend) (*UintUtilsLib, error) {
	contract, err := bindUintUtilsLib(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &UintUtilsLib{UintUtilsLibCaller: UintUtilsLibCaller{contract: contract}, UintUtilsLibTransactor: UintUtilsLibTransactor{contract: contract}, UintUtilsLibFilterer: UintUtilsLibFilterer{contract: contract}}, nil
}

// NewUintUtilsLibCaller creates a new read-only instance of UintUtilsLib, bound to a specific deployed contract.
func NewUintUtilsLibCaller(address common.Address, caller bind.ContractCaller) (*UintUtilsLibCaller, error) {
	contract, err := bindUintUtilsLib(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &UintUtilsLibCaller{contract: contract}, nil
}

// NewUintUtilsLibTransactor creates a new write-only instance of UintUtilsLib, bound to a specific deployed contract.
func NewUintUtilsLibTransactor(address common.Address, transactor bind.ContractTransactor) (*UintUtilsLibTransactor, error) {
	contract, err := bindUintUtilsLib(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &UintUtilsLibTransactor{contract: contract}, nil
}

// NewUintUtilsLibFilterer creates a new log filterer instance of UintUtilsLib, bound to a specific deployed contract.
func NewUintUtilsLibFilterer(address common.Address, filterer bind.ContractFilterer) (*UintUtilsLibFilterer, error) {
	contract, err := bindUintUtilsLib(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &UintUtilsLibFilterer{contract: contract}, nil
}

// bindUintUtilsLib binds a generic wrapper to an already deployed contract.
func bindUintUtilsLib(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := UintUtilsLibMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_UintUtilsLib *UintUtilsLibRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _UintUtilsLib.Contract.UintUtilsLibCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_UintUtilsLib *UintUtilsLibRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _UintUtilsLib.Contract.UintUtilsLibTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_UintUtilsLib *UintUtilsLibRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _UintUtilsLib.Contract.UintUtilsLibTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_UintUtilsLib *UintUtilsLibCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _UintUtilsLib.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_UintUtilsLib *UintUtilsLibTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _UintUtilsLib.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_UintUtilsLib *UintUtilsLibTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _UintUtilsLib.Contract.contract.Transact(opts, method, params...)
}
