// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package assertionStakingPool_interfacesgen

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

// ConfigData is an auto generated low-level Go binding around an user-defined struct.
type ConfigData struct {
	WasmModuleRoot             [32]byte
	RequiredStake              *big.Int
	ChallengeManager           common.Address
	ConfirmPeriodBlocks        uint64
	TargetParentChainBlockHash [32]byte
}

// CreateEdgeArgs is an auto generated low-level Go binding around an user-defined struct.
type CreateEdgeArgs struct {
	Level          uint8
	EndHistoryRoot [32]byte
	EndHeight      *big.Int
	ClaimId        [32]byte
	PrefixProof    []byte
	Proof          []byte
}

// GlobalState is an auto generated low-level Go binding around an user-defined struct.
type GlobalState struct {
	Bytes32Vals [2][32]byte
	U64Vals     [2]uint64
}

// IAbsBoldStakingPoolMetaData contains all meta data concerning the IAbsBoldStakingPool contract.
var IAbsBoldStakingPoolMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"}],\"name\":\"AmountExceedsBalance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroAmount\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"StakeDeposited\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"StakeWithdrawn\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"depositBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"depositIntoPool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"stakeToken\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"withdrawFromPool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"withdrawFromPool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// IAbsBoldStakingPoolABI is the input ABI used to generate the binding from.
// Deprecated: Use IAbsBoldStakingPoolMetaData.ABI instead.
var IAbsBoldStakingPoolABI = IAbsBoldStakingPoolMetaData.ABI

// IAbsBoldStakingPool is an auto generated Go binding around an Ethereum contract.
type IAbsBoldStakingPool struct {
	IAbsBoldStakingPoolCaller     // Read-only binding to the contract
	IAbsBoldStakingPoolTransactor // Write-only binding to the contract
	IAbsBoldStakingPoolFilterer   // Log filterer for contract events
}

// IAbsBoldStakingPoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type IAbsBoldStakingPoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IAbsBoldStakingPoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IAbsBoldStakingPoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IAbsBoldStakingPoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IAbsBoldStakingPoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IAbsBoldStakingPoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IAbsBoldStakingPoolSession struct {
	Contract     *IAbsBoldStakingPool // Generic contract binding to set the session for
	CallOpts     bind.CallOpts        // Call options to use throughout this session
	TransactOpts bind.TransactOpts    // Transaction auth options to use throughout this session
}

// IAbsBoldStakingPoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IAbsBoldStakingPoolCallerSession struct {
	Contract *IAbsBoldStakingPoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts              // Call options to use throughout this session
}

// IAbsBoldStakingPoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IAbsBoldStakingPoolTransactorSession struct {
	Contract     *IAbsBoldStakingPoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts              // Transaction auth options to use throughout this session
}

// IAbsBoldStakingPoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type IAbsBoldStakingPoolRaw struct {
	Contract *IAbsBoldStakingPool // Generic contract binding to access the raw methods on
}

// IAbsBoldStakingPoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IAbsBoldStakingPoolCallerRaw struct {
	Contract *IAbsBoldStakingPoolCaller // Generic read-only contract binding to access the raw methods on
}

// IAbsBoldStakingPoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IAbsBoldStakingPoolTransactorRaw struct {
	Contract *IAbsBoldStakingPoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIAbsBoldStakingPool creates a new instance of IAbsBoldStakingPool, bound to a specific deployed contract.
func NewIAbsBoldStakingPool(address common.Address, backend bind.ContractBackend) (*IAbsBoldStakingPool, error) {
	contract, err := bindIAbsBoldStakingPool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IAbsBoldStakingPool{IAbsBoldStakingPoolCaller: IAbsBoldStakingPoolCaller{contract: contract}, IAbsBoldStakingPoolTransactor: IAbsBoldStakingPoolTransactor{contract: contract}, IAbsBoldStakingPoolFilterer: IAbsBoldStakingPoolFilterer{contract: contract}}, nil
}

// NewIAbsBoldStakingPoolCaller creates a new read-only instance of IAbsBoldStakingPool, bound to a specific deployed contract.
func NewIAbsBoldStakingPoolCaller(address common.Address, caller bind.ContractCaller) (*IAbsBoldStakingPoolCaller, error) {
	contract, err := bindIAbsBoldStakingPool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IAbsBoldStakingPoolCaller{contract: contract}, nil
}

// NewIAbsBoldStakingPoolTransactor creates a new write-only instance of IAbsBoldStakingPool, bound to a specific deployed contract.
func NewIAbsBoldStakingPoolTransactor(address common.Address, transactor bind.ContractTransactor) (*IAbsBoldStakingPoolTransactor, error) {
	contract, err := bindIAbsBoldStakingPool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IAbsBoldStakingPoolTransactor{contract: contract}, nil
}

// NewIAbsBoldStakingPoolFilterer creates a new log filterer instance of IAbsBoldStakingPool, bound to a specific deployed contract.
func NewIAbsBoldStakingPoolFilterer(address common.Address, filterer bind.ContractFilterer) (*IAbsBoldStakingPoolFilterer, error) {
	contract, err := bindIAbsBoldStakingPool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IAbsBoldStakingPoolFilterer{contract: contract}, nil
}

// bindIAbsBoldStakingPool binds a generic wrapper to an already deployed contract.
func bindIAbsBoldStakingPool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IAbsBoldStakingPoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IAbsBoldStakingPool *IAbsBoldStakingPoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IAbsBoldStakingPool.Contract.IAbsBoldStakingPoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IAbsBoldStakingPool *IAbsBoldStakingPoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IAbsBoldStakingPool.Contract.IAbsBoldStakingPoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IAbsBoldStakingPool *IAbsBoldStakingPoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IAbsBoldStakingPool.Contract.IAbsBoldStakingPoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IAbsBoldStakingPool *IAbsBoldStakingPoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IAbsBoldStakingPool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IAbsBoldStakingPool *IAbsBoldStakingPoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IAbsBoldStakingPool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IAbsBoldStakingPool *IAbsBoldStakingPoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IAbsBoldStakingPool.Contract.contract.Transact(opts, method, params...)
}

// DepositBalance is a free data retrieval call binding the contract method 0x956501bb.
//
// Solidity: function depositBalance(address account) view returns(uint256)
func (_IAbsBoldStakingPool *IAbsBoldStakingPoolCaller) DepositBalance(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _IAbsBoldStakingPool.contract.Call(opts, &out, "depositBalance", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DepositBalance is a free data retrieval call binding the contract method 0x956501bb.
//
// Solidity: function depositBalance(address account) view returns(uint256)
func (_IAbsBoldStakingPool *IAbsBoldStakingPoolSession) DepositBalance(account common.Address) (*big.Int, error) {
	return _IAbsBoldStakingPool.Contract.DepositBalance(&_IAbsBoldStakingPool.CallOpts, account)
}

// DepositBalance is a free data retrieval call binding the contract method 0x956501bb.
//
// Solidity: function depositBalance(address account) view returns(uint256)
func (_IAbsBoldStakingPool *IAbsBoldStakingPoolCallerSession) DepositBalance(account common.Address) (*big.Int, error) {
	return _IAbsBoldStakingPool.Contract.DepositBalance(&_IAbsBoldStakingPool.CallOpts, account)
}

// StakeToken is a free data retrieval call binding the contract method 0x51ed6a30.
//
// Solidity: function stakeToken() view returns(address)
func (_IAbsBoldStakingPool *IAbsBoldStakingPoolCaller) StakeToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _IAbsBoldStakingPool.contract.Call(opts, &out, "stakeToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// StakeToken is a free data retrieval call binding the contract method 0x51ed6a30.
//
// Solidity: function stakeToken() view returns(address)
func (_IAbsBoldStakingPool *IAbsBoldStakingPoolSession) StakeToken() (common.Address, error) {
	return _IAbsBoldStakingPool.Contract.StakeToken(&_IAbsBoldStakingPool.CallOpts)
}

// StakeToken is a free data retrieval call binding the contract method 0x51ed6a30.
//
// Solidity: function stakeToken() view returns(address)
func (_IAbsBoldStakingPool *IAbsBoldStakingPoolCallerSession) StakeToken() (common.Address, error) {
	return _IAbsBoldStakingPool.Contract.StakeToken(&_IAbsBoldStakingPool.CallOpts)
}

// DepositIntoPool is a paid mutator transaction binding the contract method 0x7476083b.
//
// Solidity: function depositIntoPool(uint256 amount) returns()
func (_IAbsBoldStakingPool *IAbsBoldStakingPoolTransactor) DepositIntoPool(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _IAbsBoldStakingPool.contract.Transact(opts, "depositIntoPool", amount)
}

// DepositIntoPool is a paid mutator transaction binding the contract method 0x7476083b.
//
// Solidity: function depositIntoPool(uint256 amount) returns()
func (_IAbsBoldStakingPool *IAbsBoldStakingPoolSession) DepositIntoPool(amount *big.Int) (*types.Transaction, error) {
	return _IAbsBoldStakingPool.Contract.DepositIntoPool(&_IAbsBoldStakingPool.TransactOpts, amount)
}

// DepositIntoPool is a paid mutator transaction binding the contract method 0x7476083b.
//
// Solidity: function depositIntoPool(uint256 amount) returns()
func (_IAbsBoldStakingPool *IAbsBoldStakingPoolTransactorSession) DepositIntoPool(amount *big.Int) (*types.Transaction, error) {
	return _IAbsBoldStakingPool.Contract.DepositIntoPool(&_IAbsBoldStakingPool.TransactOpts, amount)
}

// WithdrawFromPool26c0e5c5 is a paid mutator transaction binding the contract method 0x26c0e5c5.
//
// Solidity: function withdrawFromPool() returns()
func (_IAbsBoldStakingPool *IAbsBoldStakingPoolTransactor) WithdrawFromPool26c0e5c5(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IAbsBoldStakingPool.contract.Transact(opts, "withdrawFromPool")
}

// WithdrawFromPool26c0e5c5 is a paid mutator transaction binding the contract method 0x26c0e5c5.
//
// Solidity: function withdrawFromPool() returns()
func (_IAbsBoldStakingPool *IAbsBoldStakingPoolSession) WithdrawFromPool26c0e5c5() (*types.Transaction, error) {
	return _IAbsBoldStakingPool.Contract.WithdrawFromPool26c0e5c5(&_IAbsBoldStakingPool.TransactOpts)
}

// WithdrawFromPool26c0e5c5 is a paid mutator transaction binding the contract method 0x26c0e5c5.
//
// Solidity: function withdrawFromPool() returns()
func (_IAbsBoldStakingPool *IAbsBoldStakingPoolTransactorSession) WithdrawFromPool26c0e5c5() (*types.Transaction, error) {
	return _IAbsBoldStakingPool.Contract.WithdrawFromPool26c0e5c5(&_IAbsBoldStakingPool.TransactOpts)
}

// WithdrawFromPool30fc43ed is a paid mutator transaction binding the contract method 0x30fc43ed.
//
// Solidity: function withdrawFromPool(uint256 amount) returns()
func (_IAbsBoldStakingPool *IAbsBoldStakingPoolTransactor) WithdrawFromPool30fc43ed(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _IAbsBoldStakingPool.contract.Transact(opts, "withdrawFromPool0", amount)
}

// WithdrawFromPool30fc43ed is a paid mutator transaction binding the contract method 0x30fc43ed.
//
// Solidity: function withdrawFromPool(uint256 amount) returns()
func (_IAbsBoldStakingPool *IAbsBoldStakingPoolSession) WithdrawFromPool30fc43ed(amount *big.Int) (*types.Transaction, error) {
	return _IAbsBoldStakingPool.Contract.WithdrawFromPool30fc43ed(&_IAbsBoldStakingPool.TransactOpts, amount)
}

// WithdrawFromPool30fc43ed is a paid mutator transaction binding the contract method 0x30fc43ed.
//
// Solidity: function withdrawFromPool(uint256 amount) returns()
func (_IAbsBoldStakingPool *IAbsBoldStakingPoolTransactorSession) WithdrawFromPool30fc43ed(amount *big.Int) (*types.Transaction, error) {
	return _IAbsBoldStakingPool.Contract.WithdrawFromPool30fc43ed(&_IAbsBoldStakingPool.TransactOpts, amount)
}

// IAbsBoldStakingPoolStakeDepositedIterator is returned from FilterStakeDeposited and is used to iterate over the raw logs and unpacked data for StakeDeposited events raised by the IAbsBoldStakingPool contract.
type IAbsBoldStakingPoolStakeDepositedIterator struct {
	Event *IAbsBoldStakingPoolStakeDeposited // Event containing the contract specifics and raw log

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
func (it *IAbsBoldStakingPoolStakeDepositedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IAbsBoldStakingPoolStakeDeposited)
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
		it.Event = new(IAbsBoldStakingPoolStakeDeposited)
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
func (it *IAbsBoldStakingPoolStakeDepositedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IAbsBoldStakingPoolStakeDepositedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IAbsBoldStakingPoolStakeDeposited represents a StakeDeposited event raised by the IAbsBoldStakingPool contract.
type IAbsBoldStakingPoolStakeDeposited struct {
	Sender common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterStakeDeposited is a free log retrieval operation binding the contract event 0x0a7bb2e28cc4698aac06db79cf9163bfcc20719286cf59fa7d492ceda1b8edc2.
//
// Solidity: event StakeDeposited(address indexed sender, uint256 amount)
func (_IAbsBoldStakingPool *IAbsBoldStakingPoolFilterer) FilterStakeDeposited(opts *bind.FilterOpts, sender []common.Address) (*IAbsBoldStakingPoolStakeDepositedIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _IAbsBoldStakingPool.contract.FilterLogs(opts, "StakeDeposited", senderRule)
	if err != nil {
		return nil, err
	}
	return &IAbsBoldStakingPoolStakeDepositedIterator{contract: _IAbsBoldStakingPool.contract, event: "StakeDeposited", logs: logs, sub: sub}, nil
}

// WatchStakeDeposited is a free log subscription operation binding the contract event 0x0a7bb2e28cc4698aac06db79cf9163bfcc20719286cf59fa7d492ceda1b8edc2.
//
// Solidity: event StakeDeposited(address indexed sender, uint256 amount)
func (_IAbsBoldStakingPool *IAbsBoldStakingPoolFilterer) WatchStakeDeposited(opts *bind.WatchOpts, sink chan<- *IAbsBoldStakingPoolStakeDeposited, sender []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _IAbsBoldStakingPool.contract.WatchLogs(opts, "StakeDeposited", senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IAbsBoldStakingPoolStakeDeposited)
				if err := _IAbsBoldStakingPool.contract.UnpackLog(event, "StakeDeposited", log); err != nil {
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

// ParseStakeDeposited is a log parse operation binding the contract event 0x0a7bb2e28cc4698aac06db79cf9163bfcc20719286cf59fa7d492ceda1b8edc2.
//
// Solidity: event StakeDeposited(address indexed sender, uint256 amount)
func (_IAbsBoldStakingPool *IAbsBoldStakingPoolFilterer) ParseStakeDeposited(log types.Log) (*IAbsBoldStakingPoolStakeDeposited, error) {
	event := new(IAbsBoldStakingPoolStakeDeposited)
	if err := _IAbsBoldStakingPool.contract.UnpackLog(event, "StakeDeposited", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IAbsBoldStakingPoolStakeWithdrawnIterator is returned from FilterStakeWithdrawn and is used to iterate over the raw logs and unpacked data for StakeWithdrawn events raised by the IAbsBoldStakingPool contract.
type IAbsBoldStakingPoolStakeWithdrawnIterator struct {
	Event *IAbsBoldStakingPoolStakeWithdrawn // Event containing the contract specifics and raw log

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
func (it *IAbsBoldStakingPoolStakeWithdrawnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IAbsBoldStakingPoolStakeWithdrawn)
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
		it.Event = new(IAbsBoldStakingPoolStakeWithdrawn)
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
func (it *IAbsBoldStakingPoolStakeWithdrawnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IAbsBoldStakingPoolStakeWithdrawnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IAbsBoldStakingPoolStakeWithdrawn represents a StakeWithdrawn event raised by the IAbsBoldStakingPool contract.
type IAbsBoldStakingPoolStakeWithdrawn struct {
	Sender common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterStakeWithdrawn is a free log retrieval operation binding the contract event 0x8108595eb6bad3acefa9da467d90cc2217686d5c5ac85460f8b7849c840645fc.
//
// Solidity: event StakeWithdrawn(address indexed sender, uint256 amount)
func (_IAbsBoldStakingPool *IAbsBoldStakingPoolFilterer) FilterStakeWithdrawn(opts *bind.FilterOpts, sender []common.Address) (*IAbsBoldStakingPoolStakeWithdrawnIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _IAbsBoldStakingPool.contract.FilterLogs(opts, "StakeWithdrawn", senderRule)
	if err != nil {
		return nil, err
	}
	return &IAbsBoldStakingPoolStakeWithdrawnIterator{contract: _IAbsBoldStakingPool.contract, event: "StakeWithdrawn", logs: logs, sub: sub}, nil
}

// WatchStakeWithdrawn is a free log subscription operation binding the contract event 0x8108595eb6bad3acefa9da467d90cc2217686d5c5ac85460f8b7849c840645fc.
//
// Solidity: event StakeWithdrawn(address indexed sender, uint256 amount)
func (_IAbsBoldStakingPool *IAbsBoldStakingPoolFilterer) WatchStakeWithdrawn(opts *bind.WatchOpts, sink chan<- *IAbsBoldStakingPoolStakeWithdrawn, sender []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _IAbsBoldStakingPool.contract.WatchLogs(opts, "StakeWithdrawn", senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IAbsBoldStakingPoolStakeWithdrawn)
				if err := _IAbsBoldStakingPool.contract.UnpackLog(event, "StakeWithdrawn", log); err != nil {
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

// ParseStakeWithdrawn is a log parse operation binding the contract event 0x8108595eb6bad3acefa9da467d90cc2217686d5c5ac85460f8b7849c840645fc.
//
// Solidity: event StakeWithdrawn(address indexed sender, uint256 amount)
func (_IAbsBoldStakingPool *IAbsBoldStakingPoolFilterer) ParseStakeWithdrawn(log types.Log) (*IAbsBoldStakingPoolStakeWithdrawn, error) {
	event := new(IAbsBoldStakingPoolStakeWithdrawn)
	if err := _IAbsBoldStakingPool.contract.UnpackLog(event, "StakeWithdrawn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IAssertionStakingPoolMetaData contains all meta data concerning the IAssertionStakingPool contract.
var IAssertionStakingPoolMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"}],\"name\":\"AmountExceedsBalance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EmptyAssertionId\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroAmount\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"StakeDeposited\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"StakeWithdrawn\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"assertionHash\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"prevPrevAssertionHash\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"sequencerBatchAcc\",\"type\":\"bytes32\"},{\"components\":[{\"internalType\":\"bytes32\",\"name\":\"wasmModuleRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"requiredStake\",\"type\":\"uint256\"},{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"uint64\",\"name\":\"confirmPeriodBlocks\",\"type\":\"uint64\"},{\"internalType\":\"bytes32\",\"name\":\"targetParentChainBlockHash\",\"type\":\"bytes32\"}],\"internalType\":\"structConfigData\",\"name\":\"configData\",\"type\":\"tuple\"}],\"internalType\":\"structBeforeStateData\",\"name\":\"beforeStateData\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"beforeState\",\"type\":\"tuple\"},{\"components\":[{\"components\":[{\"internalType\":\"bytes32[2]\",\"name\":\"bytes32Vals\",\"type\":\"bytes32[2]\"},{\"internalType\":\"uint64[2]\",\"name\":\"u64Vals\",\"type\":\"uint64[2]\"}],\"internalType\":\"structGlobalState\",\"name\":\"globalState\",\"type\":\"tuple\"},{\"internalType\":\"enumMachineStatus\",\"name\":\"machineStatus\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"}],\"internalType\":\"structAssertionState\",\"name\":\"afterState\",\"type\":\"tuple\"}],\"internalType\":\"structAssertionInputs\",\"name\":\"assertionInputs\",\"type\":\"tuple\"}],\"name\":\"createAssertion\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"depositBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"depositIntoPool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"makeStakeWithdrawable\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"makeStakeWithdrawableAndWithdrawBackIntoPool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"rollup\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"stakeToken\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"withdrawFromPool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"withdrawFromPool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"withdrawStakeBackIntoPool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// IAssertionStakingPoolABI is the input ABI used to generate the binding from.
// Deprecated: Use IAssertionStakingPoolMetaData.ABI instead.
var IAssertionStakingPoolABI = IAssertionStakingPoolMetaData.ABI

// IAssertionStakingPool is an auto generated Go binding around an Ethereum contract.
type IAssertionStakingPool struct {
	IAssertionStakingPoolCaller     // Read-only binding to the contract
	IAssertionStakingPoolTransactor // Write-only binding to the contract
	IAssertionStakingPoolFilterer   // Log filterer for contract events
}

// IAssertionStakingPoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type IAssertionStakingPoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IAssertionStakingPoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IAssertionStakingPoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IAssertionStakingPoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IAssertionStakingPoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IAssertionStakingPoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IAssertionStakingPoolSession struct {
	Contract     *IAssertionStakingPool // Generic contract binding to set the session for
	CallOpts     bind.CallOpts          // Call options to use throughout this session
	TransactOpts bind.TransactOpts      // Transaction auth options to use throughout this session
}

// IAssertionStakingPoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IAssertionStakingPoolCallerSession struct {
	Contract *IAssertionStakingPoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                // Call options to use throughout this session
}

// IAssertionStakingPoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IAssertionStakingPoolTransactorSession struct {
	Contract     *IAssertionStakingPoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                // Transaction auth options to use throughout this session
}

// IAssertionStakingPoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type IAssertionStakingPoolRaw struct {
	Contract *IAssertionStakingPool // Generic contract binding to access the raw methods on
}

// IAssertionStakingPoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IAssertionStakingPoolCallerRaw struct {
	Contract *IAssertionStakingPoolCaller // Generic read-only contract binding to access the raw methods on
}

// IAssertionStakingPoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IAssertionStakingPoolTransactorRaw struct {
	Contract *IAssertionStakingPoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIAssertionStakingPool creates a new instance of IAssertionStakingPool, bound to a specific deployed contract.
func NewIAssertionStakingPool(address common.Address, backend bind.ContractBackend) (*IAssertionStakingPool, error) {
	contract, err := bindIAssertionStakingPool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IAssertionStakingPool{IAssertionStakingPoolCaller: IAssertionStakingPoolCaller{contract: contract}, IAssertionStakingPoolTransactor: IAssertionStakingPoolTransactor{contract: contract}, IAssertionStakingPoolFilterer: IAssertionStakingPoolFilterer{contract: contract}}, nil
}

// NewIAssertionStakingPoolCaller creates a new read-only instance of IAssertionStakingPool, bound to a specific deployed contract.
func NewIAssertionStakingPoolCaller(address common.Address, caller bind.ContractCaller) (*IAssertionStakingPoolCaller, error) {
	contract, err := bindIAssertionStakingPool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IAssertionStakingPoolCaller{contract: contract}, nil
}

// NewIAssertionStakingPoolTransactor creates a new write-only instance of IAssertionStakingPool, bound to a specific deployed contract.
func NewIAssertionStakingPoolTransactor(address common.Address, transactor bind.ContractTransactor) (*IAssertionStakingPoolTransactor, error) {
	contract, err := bindIAssertionStakingPool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IAssertionStakingPoolTransactor{contract: contract}, nil
}

// NewIAssertionStakingPoolFilterer creates a new log filterer instance of IAssertionStakingPool, bound to a specific deployed contract.
func NewIAssertionStakingPoolFilterer(address common.Address, filterer bind.ContractFilterer) (*IAssertionStakingPoolFilterer, error) {
	contract, err := bindIAssertionStakingPool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IAssertionStakingPoolFilterer{contract: contract}, nil
}

// bindIAssertionStakingPool binds a generic wrapper to an already deployed contract.
func bindIAssertionStakingPool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IAssertionStakingPoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IAssertionStakingPool *IAssertionStakingPoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IAssertionStakingPool.Contract.IAssertionStakingPoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IAssertionStakingPool *IAssertionStakingPoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IAssertionStakingPool.Contract.IAssertionStakingPoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IAssertionStakingPool *IAssertionStakingPoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IAssertionStakingPool.Contract.IAssertionStakingPoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IAssertionStakingPool *IAssertionStakingPoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IAssertionStakingPool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IAssertionStakingPool *IAssertionStakingPoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IAssertionStakingPool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IAssertionStakingPool *IAssertionStakingPoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IAssertionStakingPool.Contract.contract.Transact(opts, method, params...)
}

// AssertionHash is a free data retrieval call binding the contract method 0x2113ed21.
//
// Solidity: function assertionHash() view returns(bytes32)
func (_IAssertionStakingPool *IAssertionStakingPoolCaller) AssertionHash(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _IAssertionStakingPool.contract.Call(opts, &out, "assertionHash")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// AssertionHash is a free data retrieval call binding the contract method 0x2113ed21.
//
// Solidity: function assertionHash() view returns(bytes32)
func (_IAssertionStakingPool *IAssertionStakingPoolSession) AssertionHash() ([32]byte, error) {
	return _IAssertionStakingPool.Contract.AssertionHash(&_IAssertionStakingPool.CallOpts)
}

// AssertionHash is a free data retrieval call binding the contract method 0x2113ed21.
//
// Solidity: function assertionHash() view returns(bytes32)
func (_IAssertionStakingPool *IAssertionStakingPoolCallerSession) AssertionHash() ([32]byte, error) {
	return _IAssertionStakingPool.Contract.AssertionHash(&_IAssertionStakingPool.CallOpts)
}

// DepositBalance is a free data retrieval call binding the contract method 0x956501bb.
//
// Solidity: function depositBalance(address account) view returns(uint256)
func (_IAssertionStakingPool *IAssertionStakingPoolCaller) DepositBalance(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _IAssertionStakingPool.contract.Call(opts, &out, "depositBalance", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DepositBalance is a free data retrieval call binding the contract method 0x956501bb.
//
// Solidity: function depositBalance(address account) view returns(uint256)
func (_IAssertionStakingPool *IAssertionStakingPoolSession) DepositBalance(account common.Address) (*big.Int, error) {
	return _IAssertionStakingPool.Contract.DepositBalance(&_IAssertionStakingPool.CallOpts, account)
}

// DepositBalance is a free data retrieval call binding the contract method 0x956501bb.
//
// Solidity: function depositBalance(address account) view returns(uint256)
func (_IAssertionStakingPool *IAssertionStakingPoolCallerSession) DepositBalance(account common.Address) (*big.Int, error) {
	return _IAssertionStakingPool.Contract.DepositBalance(&_IAssertionStakingPool.CallOpts, account)
}

// Rollup is a free data retrieval call binding the contract method 0xcb23bcb5.
//
// Solidity: function rollup() view returns(address)
func (_IAssertionStakingPool *IAssertionStakingPoolCaller) Rollup(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _IAssertionStakingPool.contract.Call(opts, &out, "rollup")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Rollup is a free data retrieval call binding the contract method 0xcb23bcb5.
//
// Solidity: function rollup() view returns(address)
func (_IAssertionStakingPool *IAssertionStakingPoolSession) Rollup() (common.Address, error) {
	return _IAssertionStakingPool.Contract.Rollup(&_IAssertionStakingPool.CallOpts)
}

// Rollup is a free data retrieval call binding the contract method 0xcb23bcb5.
//
// Solidity: function rollup() view returns(address)
func (_IAssertionStakingPool *IAssertionStakingPoolCallerSession) Rollup() (common.Address, error) {
	return _IAssertionStakingPool.Contract.Rollup(&_IAssertionStakingPool.CallOpts)
}

// StakeToken is a free data retrieval call binding the contract method 0x51ed6a30.
//
// Solidity: function stakeToken() view returns(address)
func (_IAssertionStakingPool *IAssertionStakingPoolCaller) StakeToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _IAssertionStakingPool.contract.Call(opts, &out, "stakeToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// StakeToken is a free data retrieval call binding the contract method 0x51ed6a30.
//
// Solidity: function stakeToken() view returns(address)
func (_IAssertionStakingPool *IAssertionStakingPoolSession) StakeToken() (common.Address, error) {
	return _IAssertionStakingPool.Contract.StakeToken(&_IAssertionStakingPool.CallOpts)
}

// StakeToken is a free data retrieval call binding the contract method 0x51ed6a30.
//
// Solidity: function stakeToken() view returns(address)
func (_IAssertionStakingPool *IAssertionStakingPoolCallerSession) StakeToken() (common.Address, error) {
	return _IAssertionStakingPool.Contract.StakeToken(&_IAssertionStakingPool.CallOpts)
}

// CreateAssertion is a paid mutator transaction binding the contract method 0x9ec59366.
//
// Solidity: function createAssertion(((bytes32,bytes32,(bytes32,uint256,address,uint64,bytes32)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertionInputs) returns()
func (_IAssertionStakingPool *IAssertionStakingPoolTransactor) CreateAssertion(opts *bind.TransactOpts, assertionInputs AssertionInputs) (*types.Transaction, error) {
	return _IAssertionStakingPool.contract.Transact(opts, "createAssertion", assertionInputs)
}

// CreateAssertion is a paid mutator transaction binding the contract method 0x9ec59366.
//
// Solidity: function createAssertion(((bytes32,bytes32,(bytes32,uint256,address,uint64,bytes32)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertionInputs) returns()
func (_IAssertionStakingPool *IAssertionStakingPoolSession) CreateAssertion(assertionInputs AssertionInputs) (*types.Transaction, error) {
	return _IAssertionStakingPool.Contract.CreateAssertion(&_IAssertionStakingPool.TransactOpts, assertionInputs)
}

// CreateAssertion is a paid mutator transaction binding the contract method 0x9ec59366.
//
// Solidity: function createAssertion(((bytes32,bytes32,(bytes32,uint256,address,uint64,bytes32)),((bytes32[2],uint64[2]),uint8,bytes32),((bytes32[2],uint64[2]),uint8,bytes32)) assertionInputs) returns()
func (_IAssertionStakingPool *IAssertionStakingPoolTransactorSession) CreateAssertion(assertionInputs AssertionInputs) (*types.Transaction, error) {
	return _IAssertionStakingPool.Contract.CreateAssertion(&_IAssertionStakingPool.TransactOpts, assertionInputs)
}

// DepositIntoPool is a paid mutator transaction binding the contract method 0x7476083b.
//
// Solidity: function depositIntoPool(uint256 amount) returns()
func (_IAssertionStakingPool *IAssertionStakingPoolTransactor) DepositIntoPool(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _IAssertionStakingPool.contract.Transact(opts, "depositIntoPool", amount)
}

// DepositIntoPool is a paid mutator transaction binding the contract method 0x7476083b.
//
// Solidity: function depositIntoPool(uint256 amount) returns()
func (_IAssertionStakingPool *IAssertionStakingPoolSession) DepositIntoPool(amount *big.Int) (*types.Transaction, error) {
	return _IAssertionStakingPool.Contract.DepositIntoPool(&_IAssertionStakingPool.TransactOpts, amount)
}

// DepositIntoPool is a paid mutator transaction binding the contract method 0x7476083b.
//
// Solidity: function depositIntoPool(uint256 amount) returns()
func (_IAssertionStakingPool *IAssertionStakingPoolTransactorSession) DepositIntoPool(amount *big.Int) (*types.Transaction, error) {
	return _IAssertionStakingPool.Contract.DepositIntoPool(&_IAssertionStakingPool.TransactOpts, amount)
}

// MakeStakeWithdrawable is a paid mutator transaction binding the contract method 0x930412af.
//
// Solidity: function makeStakeWithdrawable() returns()
func (_IAssertionStakingPool *IAssertionStakingPoolTransactor) MakeStakeWithdrawable(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IAssertionStakingPool.contract.Transact(opts, "makeStakeWithdrawable")
}

// MakeStakeWithdrawable is a paid mutator transaction binding the contract method 0x930412af.
//
// Solidity: function makeStakeWithdrawable() returns()
func (_IAssertionStakingPool *IAssertionStakingPoolSession) MakeStakeWithdrawable() (*types.Transaction, error) {
	return _IAssertionStakingPool.Contract.MakeStakeWithdrawable(&_IAssertionStakingPool.TransactOpts)
}

// MakeStakeWithdrawable is a paid mutator transaction binding the contract method 0x930412af.
//
// Solidity: function makeStakeWithdrawable() returns()
func (_IAssertionStakingPool *IAssertionStakingPoolTransactorSession) MakeStakeWithdrawable() (*types.Transaction, error) {
	return _IAssertionStakingPool.Contract.MakeStakeWithdrawable(&_IAssertionStakingPool.TransactOpts)
}

// MakeStakeWithdrawableAndWithdrawBackIntoPool is a paid mutator transaction binding the contract method 0x6b74d515.
//
// Solidity: function makeStakeWithdrawableAndWithdrawBackIntoPool() returns()
func (_IAssertionStakingPool *IAssertionStakingPoolTransactor) MakeStakeWithdrawableAndWithdrawBackIntoPool(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IAssertionStakingPool.contract.Transact(opts, "makeStakeWithdrawableAndWithdrawBackIntoPool")
}

// MakeStakeWithdrawableAndWithdrawBackIntoPool is a paid mutator transaction binding the contract method 0x6b74d515.
//
// Solidity: function makeStakeWithdrawableAndWithdrawBackIntoPool() returns()
func (_IAssertionStakingPool *IAssertionStakingPoolSession) MakeStakeWithdrawableAndWithdrawBackIntoPool() (*types.Transaction, error) {
	return _IAssertionStakingPool.Contract.MakeStakeWithdrawableAndWithdrawBackIntoPool(&_IAssertionStakingPool.TransactOpts)
}

// MakeStakeWithdrawableAndWithdrawBackIntoPool is a paid mutator transaction binding the contract method 0x6b74d515.
//
// Solidity: function makeStakeWithdrawableAndWithdrawBackIntoPool() returns()
func (_IAssertionStakingPool *IAssertionStakingPoolTransactorSession) MakeStakeWithdrawableAndWithdrawBackIntoPool() (*types.Transaction, error) {
	return _IAssertionStakingPool.Contract.MakeStakeWithdrawableAndWithdrawBackIntoPool(&_IAssertionStakingPool.TransactOpts)
}

// WithdrawFromPool26c0e5c5 is a paid mutator transaction binding the contract method 0x26c0e5c5.
//
// Solidity: function withdrawFromPool() returns()
func (_IAssertionStakingPool *IAssertionStakingPoolTransactor) WithdrawFromPool26c0e5c5(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IAssertionStakingPool.contract.Transact(opts, "withdrawFromPool")
}

// WithdrawFromPool26c0e5c5 is a paid mutator transaction binding the contract method 0x26c0e5c5.
//
// Solidity: function withdrawFromPool() returns()
func (_IAssertionStakingPool *IAssertionStakingPoolSession) WithdrawFromPool26c0e5c5() (*types.Transaction, error) {
	return _IAssertionStakingPool.Contract.WithdrawFromPool26c0e5c5(&_IAssertionStakingPool.TransactOpts)
}

// WithdrawFromPool26c0e5c5 is a paid mutator transaction binding the contract method 0x26c0e5c5.
//
// Solidity: function withdrawFromPool() returns()
func (_IAssertionStakingPool *IAssertionStakingPoolTransactorSession) WithdrawFromPool26c0e5c5() (*types.Transaction, error) {
	return _IAssertionStakingPool.Contract.WithdrawFromPool26c0e5c5(&_IAssertionStakingPool.TransactOpts)
}

// WithdrawFromPool30fc43ed is a paid mutator transaction binding the contract method 0x30fc43ed.
//
// Solidity: function withdrawFromPool(uint256 amount) returns()
func (_IAssertionStakingPool *IAssertionStakingPoolTransactor) WithdrawFromPool30fc43ed(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _IAssertionStakingPool.contract.Transact(opts, "withdrawFromPool0", amount)
}

// WithdrawFromPool30fc43ed is a paid mutator transaction binding the contract method 0x30fc43ed.
//
// Solidity: function withdrawFromPool(uint256 amount) returns()
func (_IAssertionStakingPool *IAssertionStakingPoolSession) WithdrawFromPool30fc43ed(amount *big.Int) (*types.Transaction, error) {
	return _IAssertionStakingPool.Contract.WithdrawFromPool30fc43ed(&_IAssertionStakingPool.TransactOpts, amount)
}

// WithdrawFromPool30fc43ed is a paid mutator transaction binding the contract method 0x30fc43ed.
//
// Solidity: function withdrawFromPool(uint256 amount) returns()
func (_IAssertionStakingPool *IAssertionStakingPoolTransactorSession) WithdrawFromPool30fc43ed(amount *big.Int) (*types.Transaction, error) {
	return _IAssertionStakingPool.Contract.WithdrawFromPool30fc43ed(&_IAssertionStakingPool.TransactOpts, amount)
}

// WithdrawStakeBackIntoPool is a paid mutator transaction binding the contract method 0x9451944d.
//
// Solidity: function withdrawStakeBackIntoPool() returns()
func (_IAssertionStakingPool *IAssertionStakingPoolTransactor) WithdrawStakeBackIntoPool(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IAssertionStakingPool.contract.Transact(opts, "withdrawStakeBackIntoPool")
}

// WithdrawStakeBackIntoPool is a paid mutator transaction binding the contract method 0x9451944d.
//
// Solidity: function withdrawStakeBackIntoPool() returns()
func (_IAssertionStakingPool *IAssertionStakingPoolSession) WithdrawStakeBackIntoPool() (*types.Transaction, error) {
	return _IAssertionStakingPool.Contract.WithdrawStakeBackIntoPool(&_IAssertionStakingPool.TransactOpts)
}

// WithdrawStakeBackIntoPool is a paid mutator transaction binding the contract method 0x9451944d.
//
// Solidity: function withdrawStakeBackIntoPool() returns()
func (_IAssertionStakingPool *IAssertionStakingPoolTransactorSession) WithdrawStakeBackIntoPool() (*types.Transaction, error) {
	return _IAssertionStakingPool.Contract.WithdrawStakeBackIntoPool(&_IAssertionStakingPool.TransactOpts)
}

// IAssertionStakingPoolStakeDepositedIterator is returned from FilterStakeDeposited and is used to iterate over the raw logs and unpacked data for StakeDeposited events raised by the IAssertionStakingPool contract.
type IAssertionStakingPoolStakeDepositedIterator struct {
	Event *IAssertionStakingPoolStakeDeposited // Event containing the contract specifics and raw log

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
func (it *IAssertionStakingPoolStakeDepositedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IAssertionStakingPoolStakeDeposited)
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
		it.Event = new(IAssertionStakingPoolStakeDeposited)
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
func (it *IAssertionStakingPoolStakeDepositedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IAssertionStakingPoolStakeDepositedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IAssertionStakingPoolStakeDeposited represents a StakeDeposited event raised by the IAssertionStakingPool contract.
type IAssertionStakingPoolStakeDeposited struct {
	Sender common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterStakeDeposited is a free log retrieval operation binding the contract event 0x0a7bb2e28cc4698aac06db79cf9163bfcc20719286cf59fa7d492ceda1b8edc2.
//
// Solidity: event StakeDeposited(address indexed sender, uint256 amount)
func (_IAssertionStakingPool *IAssertionStakingPoolFilterer) FilterStakeDeposited(opts *bind.FilterOpts, sender []common.Address) (*IAssertionStakingPoolStakeDepositedIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _IAssertionStakingPool.contract.FilterLogs(opts, "StakeDeposited", senderRule)
	if err != nil {
		return nil, err
	}
	return &IAssertionStakingPoolStakeDepositedIterator{contract: _IAssertionStakingPool.contract, event: "StakeDeposited", logs: logs, sub: sub}, nil
}

// WatchStakeDeposited is a free log subscription operation binding the contract event 0x0a7bb2e28cc4698aac06db79cf9163bfcc20719286cf59fa7d492ceda1b8edc2.
//
// Solidity: event StakeDeposited(address indexed sender, uint256 amount)
func (_IAssertionStakingPool *IAssertionStakingPoolFilterer) WatchStakeDeposited(opts *bind.WatchOpts, sink chan<- *IAssertionStakingPoolStakeDeposited, sender []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _IAssertionStakingPool.contract.WatchLogs(opts, "StakeDeposited", senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IAssertionStakingPoolStakeDeposited)
				if err := _IAssertionStakingPool.contract.UnpackLog(event, "StakeDeposited", log); err != nil {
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

// ParseStakeDeposited is a log parse operation binding the contract event 0x0a7bb2e28cc4698aac06db79cf9163bfcc20719286cf59fa7d492ceda1b8edc2.
//
// Solidity: event StakeDeposited(address indexed sender, uint256 amount)
func (_IAssertionStakingPool *IAssertionStakingPoolFilterer) ParseStakeDeposited(log types.Log) (*IAssertionStakingPoolStakeDeposited, error) {
	event := new(IAssertionStakingPoolStakeDeposited)
	if err := _IAssertionStakingPool.contract.UnpackLog(event, "StakeDeposited", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IAssertionStakingPoolStakeWithdrawnIterator is returned from FilterStakeWithdrawn and is used to iterate over the raw logs and unpacked data for StakeWithdrawn events raised by the IAssertionStakingPool contract.
type IAssertionStakingPoolStakeWithdrawnIterator struct {
	Event *IAssertionStakingPoolStakeWithdrawn // Event containing the contract specifics and raw log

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
func (it *IAssertionStakingPoolStakeWithdrawnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IAssertionStakingPoolStakeWithdrawn)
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
		it.Event = new(IAssertionStakingPoolStakeWithdrawn)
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
func (it *IAssertionStakingPoolStakeWithdrawnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IAssertionStakingPoolStakeWithdrawnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IAssertionStakingPoolStakeWithdrawn represents a StakeWithdrawn event raised by the IAssertionStakingPool contract.
type IAssertionStakingPoolStakeWithdrawn struct {
	Sender common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterStakeWithdrawn is a free log retrieval operation binding the contract event 0x8108595eb6bad3acefa9da467d90cc2217686d5c5ac85460f8b7849c840645fc.
//
// Solidity: event StakeWithdrawn(address indexed sender, uint256 amount)
func (_IAssertionStakingPool *IAssertionStakingPoolFilterer) FilterStakeWithdrawn(opts *bind.FilterOpts, sender []common.Address) (*IAssertionStakingPoolStakeWithdrawnIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _IAssertionStakingPool.contract.FilterLogs(opts, "StakeWithdrawn", senderRule)
	if err != nil {
		return nil, err
	}
	return &IAssertionStakingPoolStakeWithdrawnIterator{contract: _IAssertionStakingPool.contract, event: "StakeWithdrawn", logs: logs, sub: sub}, nil
}

// WatchStakeWithdrawn is a free log subscription operation binding the contract event 0x8108595eb6bad3acefa9da467d90cc2217686d5c5ac85460f8b7849c840645fc.
//
// Solidity: event StakeWithdrawn(address indexed sender, uint256 amount)
func (_IAssertionStakingPool *IAssertionStakingPoolFilterer) WatchStakeWithdrawn(opts *bind.WatchOpts, sink chan<- *IAssertionStakingPoolStakeWithdrawn, sender []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _IAssertionStakingPool.contract.WatchLogs(opts, "StakeWithdrawn", senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IAssertionStakingPoolStakeWithdrawn)
				if err := _IAssertionStakingPool.contract.UnpackLog(event, "StakeWithdrawn", log); err != nil {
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

// ParseStakeWithdrawn is a log parse operation binding the contract event 0x8108595eb6bad3acefa9da467d90cc2217686d5c5ac85460f8b7849c840645fc.
//
// Solidity: event StakeWithdrawn(address indexed sender, uint256 amount)
func (_IAssertionStakingPool *IAssertionStakingPoolFilterer) ParseStakeWithdrawn(log types.Log) (*IAssertionStakingPoolStakeWithdrawn, error) {
	event := new(IAssertionStakingPoolStakeWithdrawn)
	if err := _IAssertionStakingPool.contract.UnpackLog(event, "StakeWithdrawn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IAssertionStakingPoolCreatorMetaData contains all meta data concerning the IAssertionStakingPoolCreator contract.
var IAssertionStakingPoolCreatorMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"rollup\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"_assertionHash\",\"type\":\"bytes32\"},{\"indexed\":false,\"internalType\":\"address\",\"name\":\"assertionPool\",\"type\":\"address\"}],\"name\":\"NewAssertionPoolCreated\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_rollup\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"_assertionHash\",\"type\":\"bytes32\"}],\"name\":\"createPool\",\"outputs\":[{\"internalType\":\"contractIAssertionStakingPool\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"_rollup\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"_assertionHash\",\"type\":\"bytes32\"}],\"name\":\"getPool\",\"outputs\":[{\"internalType\":\"contractIAssertionStakingPool\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// IAssertionStakingPoolCreatorABI is the input ABI used to generate the binding from.
// Deprecated: Use IAssertionStakingPoolCreatorMetaData.ABI instead.
var IAssertionStakingPoolCreatorABI = IAssertionStakingPoolCreatorMetaData.ABI

// IAssertionStakingPoolCreator is an auto generated Go binding around an Ethereum contract.
type IAssertionStakingPoolCreator struct {
	IAssertionStakingPoolCreatorCaller     // Read-only binding to the contract
	IAssertionStakingPoolCreatorTransactor // Write-only binding to the contract
	IAssertionStakingPoolCreatorFilterer   // Log filterer for contract events
}

// IAssertionStakingPoolCreatorCaller is an auto generated read-only Go binding around an Ethereum contract.
type IAssertionStakingPoolCreatorCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IAssertionStakingPoolCreatorTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IAssertionStakingPoolCreatorTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IAssertionStakingPoolCreatorFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IAssertionStakingPoolCreatorFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IAssertionStakingPoolCreatorSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IAssertionStakingPoolCreatorSession struct {
	Contract     *IAssertionStakingPoolCreator // Generic contract binding to set the session for
	CallOpts     bind.CallOpts                 // Call options to use throughout this session
	TransactOpts bind.TransactOpts             // Transaction auth options to use throughout this session
}

// IAssertionStakingPoolCreatorCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IAssertionStakingPoolCreatorCallerSession struct {
	Contract *IAssertionStakingPoolCreatorCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                       // Call options to use throughout this session
}

// IAssertionStakingPoolCreatorTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IAssertionStakingPoolCreatorTransactorSession struct {
	Contract     *IAssertionStakingPoolCreatorTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                       // Transaction auth options to use throughout this session
}

// IAssertionStakingPoolCreatorRaw is an auto generated low-level Go binding around an Ethereum contract.
type IAssertionStakingPoolCreatorRaw struct {
	Contract *IAssertionStakingPoolCreator // Generic contract binding to access the raw methods on
}

// IAssertionStakingPoolCreatorCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IAssertionStakingPoolCreatorCallerRaw struct {
	Contract *IAssertionStakingPoolCreatorCaller // Generic read-only contract binding to access the raw methods on
}

// IAssertionStakingPoolCreatorTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IAssertionStakingPoolCreatorTransactorRaw struct {
	Contract *IAssertionStakingPoolCreatorTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIAssertionStakingPoolCreator creates a new instance of IAssertionStakingPoolCreator, bound to a specific deployed contract.
func NewIAssertionStakingPoolCreator(address common.Address, backend bind.ContractBackend) (*IAssertionStakingPoolCreator, error) {
	contract, err := bindIAssertionStakingPoolCreator(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IAssertionStakingPoolCreator{IAssertionStakingPoolCreatorCaller: IAssertionStakingPoolCreatorCaller{contract: contract}, IAssertionStakingPoolCreatorTransactor: IAssertionStakingPoolCreatorTransactor{contract: contract}, IAssertionStakingPoolCreatorFilterer: IAssertionStakingPoolCreatorFilterer{contract: contract}}, nil
}

// NewIAssertionStakingPoolCreatorCaller creates a new read-only instance of IAssertionStakingPoolCreator, bound to a specific deployed contract.
func NewIAssertionStakingPoolCreatorCaller(address common.Address, caller bind.ContractCaller) (*IAssertionStakingPoolCreatorCaller, error) {
	contract, err := bindIAssertionStakingPoolCreator(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IAssertionStakingPoolCreatorCaller{contract: contract}, nil
}

// NewIAssertionStakingPoolCreatorTransactor creates a new write-only instance of IAssertionStakingPoolCreator, bound to a specific deployed contract.
func NewIAssertionStakingPoolCreatorTransactor(address common.Address, transactor bind.ContractTransactor) (*IAssertionStakingPoolCreatorTransactor, error) {
	contract, err := bindIAssertionStakingPoolCreator(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IAssertionStakingPoolCreatorTransactor{contract: contract}, nil
}

// NewIAssertionStakingPoolCreatorFilterer creates a new log filterer instance of IAssertionStakingPoolCreator, bound to a specific deployed contract.
func NewIAssertionStakingPoolCreatorFilterer(address common.Address, filterer bind.ContractFilterer) (*IAssertionStakingPoolCreatorFilterer, error) {
	contract, err := bindIAssertionStakingPoolCreator(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IAssertionStakingPoolCreatorFilterer{contract: contract}, nil
}

// bindIAssertionStakingPoolCreator binds a generic wrapper to an already deployed contract.
func bindIAssertionStakingPoolCreator(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IAssertionStakingPoolCreatorMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IAssertionStakingPoolCreator *IAssertionStakingPoolCreatorRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IAssertionStakingPoolCreator.Contract.IAssertionStakingPoolCreatorCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IAssertionStakingPoolCreator *IAssertionStakingPoolCreatorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IAssertionStakingPoolCreator.Contract.IAssertionStakingPoolCreatorTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IAssertionStakingPoolCreator *IAssertionStakingPoolCreatorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IAssertionStakingPoolCreator.Contract.IAssertionStakingPoolCreatorTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IAssertionStakingPoolCreator *IAssertionStakingPoolCreatorCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IAssertionStakingPoolCreator.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IAssertionStakingPoolCreator *IAssertionStakingPoolCreatorTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IAssertionStakingPoolCreator.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IAssertionStakingPoolCreator *IAssertionStakingPoolCreatorTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IAssertionStakingPoolCreator.Contract.contract.Transact(opts, method, params...)
}

// GetPool is a free data retrieval call binding the contract method 0xdc082ad3.
//
// Solidity: function getPool(address _rollup, bytes32 _assertionHash) view returns(address)
func (_IAssertionStakingPoolCreator *IAssertionStakingPoolCreatorCaller) GetPool(opts *bind.CallOpts, _rollup common.Address, _assertionHash [32]byte) (common.Address, error) {
	var out []interface{}
	err := _IAssertionStakingPoolCreator.contract.Call(opts, &out, "getPool", _rollup, _assertionHash)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetPool is a free data retrieval call binding the contract method 0xdc082ad3.
//
// Solidity: function getPool(address _rollup, bytes32 _assertionHash) view returns(address)
func (_IAssertionStakingPoolCreator *IAssertionStakingPoolCreatorSession) GetPool(_rollup common.Address, _assertionHash [32]byte) (common.Address, error) {
	return _IAssertionStakingPoolCreator.Contract.GetPool(&_IAssertionStakingPoolCreator.CallOpts, _rollup, _assertionHash)
}

// GetPool is a free data retrieval call binding the contract method 0xdc082ad3.
//
// Solidity: function getPool(address _rollup, bytes32 _assertionHash) view returns(address)
func (_IAssertionStakingPoolCreator *IAssertionStakingPoolCreatorCallerSession) GetPool(_rollup common.Address, _assertionHash [32]byte) (common.Address, error) {
	return _IAssertionStakingPoolCreator.Contract.GetPool(&_IAssertionStakingPoolCreator.CallOpts, _rollup, _assertionHash)
}

// CreatePool is a paid mutator transaction binding the contract method 0x9b505aa1.
//
// Solidity: function createPool(address _rollup, bytes32 _assertionHash) returns(address)
func (_IAssertionStakingPoolCreator *IAssertionStakingPoolCreatorTransactor) CreatePool(opts *bind.TransactOpts, _rollup common.Address, _assertionHash [32]byte) (*types.Transaction, error) {
	return _IAssertionStakingPoolCreator.contract.Transact(opts, "createPool", _rollup, _assertionHash)
}

// CreatePool is a paid mutator transaction binding the contract method 0x9b505aa1.
//
// Solidity: function createPool(address _rollup, bytes32 _assertionHash) returns(address)
func (_IAssertionStakingPoolCreator *IAssertionStakingPoolCreatorSession) CreatePool(_rollup common.Address, _assertionHash [32]byte) (*types.Transaction, error) {
	return _IAssertionStakingPoolCreator.Contract.CreatePool(&_IAssertionStakingPoolCreator.TransactOpts, _rollup, _assertionHash)
}

// CreatePool is a paid mutator transaction binding the contract method 0x9b505aa1.
//
// Solidity: function createPool(address _rollup, bytes32 _assertionHash) returns(address)
func (_IAssertionStakingPoolCreator *IAssertionStakingPoolCreatorTransactorSession) CreatePool(_rollup common.Address, _assertionHash [32]byte) (*types.Transaction, error) {
	return _IAssertionStakingPoolCreator.Contract.CreatePool(&_IAssertionStakingPoolCreator.TransactOpts, _rollup, _assertionHash)
}

// IAssertionStakingPoolCreatorNewAssertionPoolCreatedIterator is returned from FilterNewAssertionPoolCreated and is used to iterate over the raw logs and unpacked data for NewAssertionPoolCreated events raised by the IAssertionStakingPoolCreator contract.
type IAssertionStakingPoolCreatorNewAssertionPoolCreatedIterator struct {
	Event *IAssertionStakingPoolCreatorNewAssertionPoolCreated // Event containing the contract specifics and raw log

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
func (it *IAssertionStakingPoolCreatorNewAssertionPoolCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IAssertionStakingPoolCreatorNewAssertionPoolCreated)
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
		it.Event = new(IAssertionStakingPoolCreatorNewAssertionPoolCreated)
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
func (it *IAssertionStakingPoolCreatorNewAssertionPoolCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IAssertionStakingPoolCreatorNewAssertionPoolCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IAssertionStakingPoolCreatorNewAssertionPoolCreated represents a NewAssertionPoolCreated event raised by the IAssertionStakingPoolCreator contract.
type IAssertionStakingPoolCreatorNewAssertionPoolCreated struct {
	Rollup        common.Address
	AssertionHash [32]byte
	AssertionPool common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterNewAssertionPoolCreated is a free log retrieval operation binding the contract event 0xd628317c6ebae87acc5dbfadeb835cb97692cc6935ea72bf37461e14a0bbee1e.
//
// Solidity: event NewAssertionPoolCreated(address indexed rollup, bytes32 indexed _assertionHash, address assertionPool)
func (_IAssertionStakingPoolCreator *IAssertionStakingPoolCreatorFilterer) FilterNewAssertionPoolCreated(opts *bind.FilterOpts, rollup []common.Address, _assertionHash [][32]byte) (*IAssertionStakingPoolCreatorNewAssertionPoolCreatedIterator, error) {

	var rollupRule []interface{}
	for _, rollupItem := range rollup {
		rollupRule = append(rollupRule, rollupItem)
	}
	var _assertionHashRule []interface{}
	for _, _assertionHashItem := range _assertionHash {
		_assertionHashRule = append(_assertionHashRule, _assertionHashItem)
	}

	logs, sub, err := _IAssertionStakingPoolCreator.contract.FilterLogs(opts, "NewAssertionPoolCreated", rollupRule, _assertionHashRule)
	if err != nil {
		return nil, err
	}
	return &IAssertionStakingPoolCreatorNewAssertionPoolCreatedIterator{contract: _IAssertionStakingPoolCreator.contract, event: "NewAssertionPoolCreated", logs: logs, sub: sub}, nil
}

// WatchNewAssertionPoolCreated is a free log subscription operation binding the contract event 0xd628317c6ebae87acc5dbfadeb835cb97692cc6935ea72bf37461e14a0bbee1e.
//
// Solidity: event NewAssertionPoolCreated(address indexed rollup, bytes32 indexed _assertionHash, address assertionPool)
func (_IAssertionStakingPoolCreator *IAssertionStakingPoolCreatorFilterer) WatchNewAssertionPoolCreated(opts *bind.WatchOpts, sink chan<- *IAssertionStakingPoolCreatorNewAssertionPoolCreated, rollup []common.Address, _assertionHash [][32]byte) (event.Subscription, error) {

	var rollupRule []interface{}
	for _, rollupItem := range rollup {
		rollupRule = append(rollupRule, rollupItem)
	}
	var _assertionHashRule []interface{}
	for _, _assertionHashItem := range _assertionHash {
		_assertionHashRule = append(_assertionHashRule, _assertionHashItem)
	}

	logs, sub, err := _IAssertionStakingPoolCreator.contract.WatchLogs(opts, "NewAssertionPoolCreated", rollupRule, _assertionHashRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IAssertionStakingPoolCreatorNewAssertionPoolCreated)
				if err := _IAssertionStakingPoolCreator.contract.UnpackLog(event, "NewAssertionPoolCreated", log); err != nil {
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

// ParseNewAssertionPoolCreated is a log parse operation binding the contract event 0xd628317c6ebae87acc5dbfadeb835cb97692cc6935ea72bf37461e14a0bbee1e.
//
// Solidity: event NewAssertionPoolCreated(address indexed rollup, bytes32 indexed _assertionHash, address assertionPool)
func (_IAssertionStakingPoolCreator *IAssertionStakingPoolCreatorFilterer) ParseNewAssertionPoolCreated(log types.Log) (*IAssertionStakingPoolCreatorNewAssertionPoolCreated, error) {
	event := new(IAssertionStakingPoolCreatorNewAssertionPoolCreated)
	if err := _IAssertionStakingPoolCreator.contract.UnpackLog(event, "NewAssertionPoolCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IEdgeStakingPoolMetaData contains all meta data concerning the IEdgeStakingPool contract.
var IEdgeStakingPoolMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"},{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"},{\"internalType\":\"uint256\",\"name\":\"balance\",\"type\":\"uint256\"}],\"name\":\"AmountExceedsBalance\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"EmptyEdgeId\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes32\",\"name\":\"actual\",\"type\":\"bytes32\"},{\"internalType\":\"bytes32\",\"name\":\"expected\",\"type\":\"bytes32\"}],\"name\":\"IncorrectEdgeId\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"ZeroAmount\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"StakeDeposited\",\"type\":\"event\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"sender\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"StakeWithdrawn\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"challengeManager\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"components\":[{\"internalType\":\"uint8\",\"name\":\"level\",\"type\":\"uint8\"},{\"internalType\":\"bytes32\",\"name\":\"endHistoryRoot\",\"type\":\"bytes32\"},{\"internalType\":\"uint256\",\"name\":\"endHeight\",\"type\":\"uint256\"},{\"internalType\":\"bytes32\",\"name\":\"claimId\",\"type\":\"bytes32\"},{\"internalType\":\"bytes\",\"name\":\"prefixProof\",\"type\":\"bytes\"},{\"internalType\":\"bytes\",\"name\":\"proof\",\"type\":\"bytes\"}],\"internalType\":\"structCreateEdgeArgs\",\"name\":\"args\",\"type\":\"tuple\"}],\"name\":\"createEdge\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"account\",\"type\":\"address\"}],\"name\":\"depositBalance\",\"outputs\":[{\"internalType\":\"uint256\",\"name\":\"\",\"type\":\"uint256\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"depositIntoPool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"edgeId\",\"outputs\":[{\"internalType\":\"bytes32\",\"name\":\"\",\"type\":\"bytes32\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"stakeToken\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"withdrawFromPool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"withdrawFromPool\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"}]",
}

// IEdgeStakingPoolABI is the input ABI used to generate the binding from.
// Deprecated: Use IEdgeStakingPoolMetaData.ABI instead.
var IEdgeStakingPoolABI = IEdgeStakingPoolMetaData.ABI

// IEdgeStakingPool is an auto generated Go binding around an Ethereum contract.
type IEdgeStakingPool struct {
	IEdgeStakingPoolCaller     // Read-only binding to the contract
	IEdgeStakingPoolTransactor // Write-only binding to the contract
	IEdgeStakingPoolFilterer   // Log filterer for contract events
}

// IEdgeStakingPoolCaller is an auto generated read-only Go binding around an Ethereum contract.
type IEdgeStakingPoolCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IEdgeStakingPoolTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IEdgeStakingPoolTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IEdgeStakingPoolFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IEdgeStakingPoolFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IEdgeStakingPoolSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IEdgeStakingPoolSession struct {
	Contract     *IEdgeStakingPool // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// IEdgeStakingPoolCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IEdgeStakingPoolCallerSession struct {
	Contract *IEdgeStakingPoolCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts           // Call options to use throughout this session
}

// IEdgeStakingPoolTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IEdgeStakingPoolTransactorSession struct {
	Contract     *IEdgeStakingPoolTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts           // Transaction auth options to use throughout this session
}

// IEdgeStakingPoolRaw is an auto generated low-level Go binding around an Ethereum contract.
type IEdgeStakingPoolRaw struct {
	Contract *IEdgeStakingPool // Generic contract binding to access the raw methods on
}

// IEdgeStakingPoolCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IEdgeStakingPoolCallerRaw struct {
	Contract *IEdgeStakingPoolCaller // Generic read-only contract binding to access the raw methods on
}

// IEdgeStakingPoolTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IEdgeStakingPoolTransactorRaw struct {
	Contract *IEdgeStakingPoolTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIEdgeStakingPool creates a new instance of IEdgeStakingPool, bound to a specific deployed contract.
func NewIEdgeStakingPool(address common.Address, backend bind.ContractBackend) (*IEdgeStakingPool, error) {
	contract, err := bindIEdgeStakingPool(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IEdgeStakingPool{IEdgeStakingPoolCaller: IEdgeStakingPoolCaller{contract: contract}, IEdgeStakingPoolTransactor: IEdgeStakingPoolTransactor{contract: contract}, IEdgeStakingPoolFilterer: IEdgeStakingPoolFilterer{contract: contract}}, nil
}

// NewIEdgeStakingPoolCaller creates a new read-only instance of IEdgeStakingPool, bound to a specific deployed contract.
func NewIEdgeStakingPoolCaller(address common.Address, caller bind.ContractCaller) (*IEdgeStakingPoolCaller, error) {
	contract, err := bindIEdgeStakingPool(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IEdgeStakingPoolCaller{contract: contract}, nil
}

// NewIEdgeStakingPoolTransactor creates a new write-only instance of IEdgeStakingPool, bound to a specific deployed contract.
func NewIEdgeStakingPoolTransactor(address common.Address, transactor bind.ContractTransactor) (*IEdgeStakingPoolTransactor, error) {
	contract, err := bindIEdgeStakingPool(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IEdgeStakingPoolTransactor{contract: contract}, nil
}

// NewIEdgeStakingPoolFilterer creates a new log filterer instance of IEdgeStakingPool, bound to a specific deployed contract.
func NewIEdgeStakingPoolFilterer(address common.Address, filterer bind.ContractFilterer) (*IEdgeStakingPoolFilterer, error) {
	contract, err := bindIEdgeStakingPool(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IEdgeStakingPoolFilterer{contract: contract}, nil
}

// bindIEdgeStakingPool binds a generic wrapper to an already deployed contract.
func bindIEdgeStakingPool(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IEdgeStakingPoolMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IEdgeStakingPool *IEdgeStakingPoolRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IEdgeStakingPool.Contract.IEdgeStakingPoolCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IEdgeStakingPool *IEdgeStakingPoolRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IEdgeStakingPool.Contract.IEdgeStakingPoolTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IEdgeStakingPool *IEdgeStakingPoolRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IEdgeStakingPool.Contract.IEdgeStakingPoolTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IEdgeStakingPool *IEdgeStakingPoolCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IEdgeStakingPool.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IEdgeStakingPool *IEdgeStakingPoolTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IEdgeStakingPool.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IEdgeStakingPool *IEdgeStakingPoolTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IEdgeStakingPool.Contract.contract.Transact(opts, method, params...)
}

// ChallengeManager is a free data retrieval call binding the contract method 0x023a96fe.
//
// Solidity: function challengeManager() view returns(address)
func (_IEdgeStakingPool *IEdgeStakingPoolCaller) ChallengeManager(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _IEdgeStakingPool.contract.Call(opts, &out, "challengeManager")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// ChallengeManager is a free data retrieval call binding the contract method 0x023a96fe.
//
// Solidity: function challengeManager() view returns(address)
func (_IEdgeStakingPool *IEdgeStakingPoolSession) ChallengeManager() (common.Address, error) {
	return _IEdgeStakingPool.Contract.ChallengeManager(&_IEdgeStakingPool.CallOpts)
}

// ChallengeManager is a free data retrieval call binding the contract method 0x023a96fe.
//
// Solidity: function challengeManager() view returns(address)
func (_IEdgeStakingPool *IEdgeStakingPoolCallerSession) ChallengeManager() (common.Address, error) {
	return _IEdgeStakingPool.Contract.ChallengeManager(&_IEdgeStakingPool.CallOpts)
}

// DepositBalance is a free data retrieval call binding the contract method 0x956501bb.
//
// Solidity: function depositBalance(address account) view returns(uint256)
func (_IEdgeStakingPool *IEdgeStakingPoolCaller) DepositBalance(opts *bind.CallOpts, account common.Address) (*big.Int, error) {
	var out []interface{}
	err := _IEdgeStakingPool.contract.Call(opts, &out, "depositBalance", account)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// DepositBalance is a free data retrieval call binding the contract method 0x956501bb.
//
// Solidity: function depositBalance(address account) view returns(uint256)
func (_IEdgeStakingPool *IEdgeStakingPoolSession) DepositBalance(account common.Address) (*big.Int, error) {
	return _IEdgeStakingPool.Contract.DepositBalance(&_IEdgeStakingPool.CallOpts, account)
}

// DepositBalance is a free data retrieval call binding the contract method 0x956501bb.
//
// Solidity: function depositBalance(address account) view returns(uint256)
func (_IEdgeStakingPool *IEdgeStakingPoolCallerSession) DepositBalance(account common.Address) (*big.Int, error) {
	return _IEdgeStakingPool.Contract.DepositBalance(&_IEdgeStakingPool.CallOpts, account)
}

// EdgeId is a free data retrieval call binding the contract method 0x9cfa2a2a.
//
// Solidity: function edgeId() view returns(bytes32)
func (_IEdgeStakingPool *IEdgeStakingPoolCaller) EdgeId(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _IEdgeStakingPool.contract.Call(opts, &out, "edgeId")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// EdgeId is a free data retrieval call binding the contract method 0x9cfa2a2a.
//
// Solidity: function edgeId() view returns(bytes32)
func (_IEdgeStakingPool *IEdgeStakingPoolSession) EdgeId() ([32]byte, error) {
	return _IEdgeStakingPool.Contract.EdgeId(&_IEdgeStakingPool.CallOpts)
}

// EdgeId is a free data retrieval call binding the contract method 0x9cfa2a2a.
//
// Solidity: function edgeId() view returns(bytes32)
func (_IEdgeStakingPool *IEdgeStakingPoolCallerSession) EdgeId() ([32]byte, error) {
	return _IEdgeStakingPool.Contract.EdgeId(&_IEdgeStakingPool.CallOpts)
}

// StakeToken is a free data retrieval call binding the contract method 0x51ed6a30.
//
// Solidity: function stakeToken() view returns(address)
func (_IEdgeStakingPool *IEdgeStakingPoolCaller) StakeToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _IEdgeStakingPool.contract.Call(opts, &out, "stakeToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// StakeToken is a free data retrieval call binding the contract method 0x51ed6a30.
//
// Solidity: function stakeToken() view returns(address)
func (_IEdgeStakingPool *IEdgeStakingPoolSession) StakeToken() (common.Address, error) {
	return _IEdgeStakingPool.Contract.StakeToken(&_IEdgeStakingPool.CallOpts)
}

// StakeToken is a free data retrieval call binding the contract method 0x51ed6a30.
//
// Solidity: function stakeToken() view returns(address)
func (_IEdgeStakingPool *IEdgeStakingPoolCallerSession) StakeToken() (common.Address, error) {
	return _IEdgeStakingPool.Contract.StakeToken(&_IEdgeStakingPool.CallOpts)
}

// CreateEdge is a paid mutator transaction binding the contract method 0xbd3eec7d.
//
// Solidity: function createEdge((uint8,bytes32,uint256,bytes32,bytes,bytes) args) returns()
func (_IEdgeStakingPool *IEdgeStakingPoolTransactor) CreateEdge(opts *bind.TransactOpts, args CreateEdgeArgs) (*types.Transaction, error) {
	return _IEdgeStakingPool.contract.Transact(opts, "createEdge", args)
}

// CreateEdge is a paid mutator transaction binding the contract method 0xbd3eec7d.
//
// Solidity: function createEdge((uint8,bytes32,uint256,bytes32,bytes,bytes) args) returns()
func (_IEdgeStakingPool *IEdgeStakingPoolSession) CreateEdge(args CreateEdgeArgs) (*types.Transaction, error) {
	return _IEdgeStakingPool.Contract.CreateEdge(&_IEdgeStakingPool.TransactOpts, args)
}

// CreateEdge is a paid mutator transaction binding the contract method 0xbd3eec7d.
//
// Solidity: function createEdge((uint8,bytes32,uint256,bytes32,bytes,bytes) args) returns()
func (_IEdgeStakingPool *IEdgeStakingPoolTransactorSession) CreateEdge(args CreateEdgeArgs) (*types.Transaction, error) {
	return _IEdgeStakingPool.Contract.CreateEdge(&_IEdgeStakingPool.TransactOpts, args)
}

// DepositIntoPool is a paid mutator transaction binding the contract method 0x7476083b.
//
// Solidity: function depositIntoPool(uint256 amount) returns()
func (_IEdgeStakingPool *IEdgeStakingPoolTransactor) DepositIntoPool(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _IEdgeStakingPool.contract.Transact(opts, "depositIntoPool", amount)
}

// DepositIntoPool is a paid mutator transaction binding the contract method 0x7476083b.
//
// Solidity: function depositIntoPool(uint256 amount) returns()
func (_IEdgeStakingPool *IEdgeStakingPoolSession) DepositIntoPool(amount *big.Int) (*types.Transaction, error) {
	return _IEdgeStakingPool.Contract.DepositIntoPool(&_IEdgeStakingPool.TransactOpts, amount)
}

// DepositIntoPool is a paid mutator transaction binding the contract method 0x7476083b.
//
// Solidity: function depositIntoPool(uint256 amount) returns()
func (_IEdgeStakingPool *IEdgeStakingPoolTransactorSession) DepositIntoPool(amount *big.Int) (*types.Transaction, error) {
	return _IEdgeStakingPool.Contract.DepositIntoPool(&_IEdgeStakingPool.TransactOpts, amount)
}

// WithdrawFromPool26c0e5c5 is a paid mutator transaction binding the contract method 0x26c0e5c5.
//
// Solidity: function withdrawFromPool() returns()
func (_IEdgeStakingPool *IEdgeStakingPoolTransactor) WithdrawFromPool26c0e5c5(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IEdgeStakingPool.contract.Transact(opts, "withdrawFromPool")
}

// WithdrawFromPool26c0e5c5 is a paid mutator transaction binding the contract method 0x26c0e5c5.
//
// Solidity: function withdrawFromPool() returns()
func (_IEdgeStakingPool *IEdgeStakingPoolSession) WithdrawFromPool26c0e5c5() (*types.Transaction, error) {
	return _IEdgeStakingPool.Contract.WithdrawFromPool26c0e5c5(&_IEdgeStakingPool.TransactOpts)
}

// WithdrawFromPool26c0e5c5 is a paid mutator transaction binding the contract method 0x26c0e5c5.
//
// Solidity: function withdrawFromPool() returns()
func (_IEdgeStakingPool *IEdgeStakingPoolTransactorSession) WithdrawFromPool26c0e5c5() (*types.Transaction, error) {
	return _IEdgeStakingPool.Contract.WithdrawFromPool26c0e5c5(&_IEdgeStakingPool.TransactOpts)
}

// WithdrawFromPool30fc43ed is a paid mutator transaction binding the contract method 0x30fc43ed.
//
// Solidity: function withdrawFromPool(uint256 amount) returns()
func (_IEdgeStakingPool *IEdgeStakingPoolTransactor) WithdrawFromPool30fc43ed(opts *bind.TransactOpts, amount *big.Int) (*types.Transaction, error) {
	return _IEdgeStakingPool.contract.Transact(opts, "withdrawFromPool0", amount)
}

// WithdrawFromPool30fc43ed is a paid mutator transaction binding the contract method 0x30fc43ed.
//
// Solidity: function withdrawFromPool(uint256 amount) returns()
func (_IEdgeStakingPool *IEdgeStakingPoolSession) WithdrawFromPool30fc43ed(amount *big.Int) (*types.Transaction, error) {
	return _IEdgeStakingPool.Contract.WithdrawFromPool30fc43ed(&_IEdgeStakingPool.TransactOpts, amount)
}

// WithdrawFromPool30fc43ed is a paid mutator transaction binding the contract method 0x30fc43ed.
//
// Solidity: function withdrawFromPool(uint256 amount) returns()
func (_IEdgeStakingPool *IEdgeStakingPoolTransactorSession) WithdrawFromPool30fc43ed(amount *big.Int) (*types.Transaction, error) {
	return _IEdgeStakingPool.Contract.WithdrawFromPool30fc43ed(&_IEdgeStakingPool.TransactOpts, amount)
}

// IEdgeStakingPoolStakeDepositedIterator is returned from FilterStakeDeposited and is used to iterate over the raw logs and unpacked data for StakeDeposited events raised by the IEdgeStakingPool contract.
type IEdgeStakingPoolStakeDepositedIterator struct {
	Event *IEdgeStakingPoolStakeDeposited // Event containing the contract specifics and raw log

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
func (it *IEdgeStakingPoolStakeDepositedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IEdgeStakingPoolStakeDeposited)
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
		it.Event = new(IEdgeStakingPoolStakeDeposited)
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
func (it *IEdgeStakingPoolStakeDepositedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IEdgeStakingPoolStakeDepositedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IEdgeStakingPoolStakeDeposited represents a StakeDeposited event raised by the IEdgeStakingPool contract.
type IEdgeStakingPoolStakeDeposited struct {
	Sender common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterStakeDeposited is a free log retrieval operation binding the contract event 0x0a7bb2e28cc4698aac06db79cf9163bfcc20719286cf59fa7d492ceda1b8edc2.
//
// Solidity: event StakeDeposited(address indexed sender, uint256 amount)
func (_IEdgeStakingPool *IEdgeStakingPoolFilterer) FilterStakeDeposited(opts *bind.FilterOpts, sender []common.Address) (*IEdgeStakingPoolStakeDepositedIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _IEdgeStakingPool.contract.FilterLogs(opts, "StakeDeposited", senderRule)
	if err != nil {
		return nil, err
	}
	return &IEdgeStakingPoolStakeDepositedIterator{contract: _IEdgeStakingPool.contract, event: "StakeDeposited", logs: logs, sub: sub}, nil
}

// WatchStakeDeposited is a free log subscription operation binding the contract event 0x0a7bb2e28cc4698aac06db79cf9163bfcc20719286cf59fa7d492ceda1b8edc2.
//
// Solidity: event StakeDeposited(address indexed sender, uint256 amount)
func (_IEdgeStakingPool *IEdgeStakingPoolFilterer) WatchStakeDeposited(opts *bind.WatchOpts, sink chan<- *IEdgeStakingPoolStakeDeposited, sender []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _IEdgeStakingPool.contract.WatchLogs(opts, "StakeDeposited", senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IEdgeStakingPoolStakeDeposited)
				if err := _IEdgeStakingPool.contract.UnpackLog(event, "StakeDeposited", log); err != nil {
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

// ParseStakeDeposited is a log parse operation binding the contract event 0x0a7bb2e28cc4698aac06db79cf9163bfcc20719286cf59fa7d492ceda1b8edc2.
//
// Solidity: event StakeDeposited(address indexed sender, uint256 amount)
func (_IEdgeStakingPool *IEdgeStakingPoolFilterer) ParseStakeDeposited(log types.Log) (*IEdgeStakingPoolStakeDeposited, error) {
	event := new(IEdgeStakingPoolStakeDeposited)
	if err := _IEdgeStakingPool.contract.UnpackLog(event, "StakeDeposited", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IEdgeStakingPoolStakeWithdrawnIterator is returned from FilterStakeWithdrawn and is used to iterate over the raw logs and unpacked data for StakeWithdrawn events raised by the IEdgeStakingPool contract.
type IEdgeStakingPoolStakeWithdrawnIterator struct {
	Event *IEdgeStakingPoolStakeWithdrawn // Event containing the contract specifics and raw log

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
func (it *IEdgeStakingPoolStakeWithdrawnIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IEdgeStakingPoolStakeWithdrawn)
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
		it.Event = new(IEdgeStakingPoolStakeWithdrawn)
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
func (it *IEdgeStakingPoolStakeWithdrawnIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IEdgeStakingPoolStakeWithdrawnIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IEdgeStakingPoolStakeWithdrawn represents a StakeWithdrawn event raised by the IEdgeStakingPool contract.
type IEdgeStakingPoolStakeWithdrawn struct {
	Sender common.Address
	Amount *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterStakeWithdrawn is a free log retrieval operation binding the contract event 0x8108595eb6bad3acefa9da467d90cc2217686d5c5ac85460f8b7849c840645fc.
//
// Solidity: event StakeWithdrawn(address indexed sender, uint256 amount)
func (_IEdgeStakingPool *IEdgeStakingPoolFilterer) FilterStakeWithdrawn(opts *bind.FilterOpts, sender []common.Address) (*IEdgeStakingPoolStakeWithdrawnIterator, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _IEdgeStakingPool.contract.FilterLogs(opts, "StakeWithdrawn", senderRule)
	if err != nil {
		return nil, err
	}
	return &IEdgeStakingPoolStakeWithdrawnIterator{contract: _IEdgeStakingPool.contract, event: "StakeWithdrawn", logs: logs, sub: sub}, nil
}

// WatchStakeWithdrawn is a free log subscription operation binding the contract event 0x8108595eb6bad3acefa9da467d90cc2217686d5c5ac85460f8b7849c840645fc.
//
// Solidity: event StakeWithdrawn(address indexed sender, uint256 amount)
func (_IEdgeStakingPool *IEdgeStakingPoolFilterer) WatchStakeWithdrawn(opts *bind.WatchOpts, sink chan<- *IEdgeStakingPoolStakeWithdrawn, sender []common.Address) (event.Subscription, error) {

	var senderRule []interface{}
	for _, senderItem := range sender {
		senderRule = append(senderRule, senderItem)
	}

	logs, sub, err := _IEdgeStakingPool.contract.WatchLogs(opts, "StakeWithdrawn", senderRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IEdgeStakingPoolStakeWithdrawn)
				if err := _IEdgeStakingPool.contract.UnpackLog(event, "StakeWithdrawn", log); err != nil {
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

// ParseStakeWithdrawn is a log parse operation binding the contract event 0x8108595eb6bad3acefa9da467d90cc2217686d5c5ac85460f8b7849c840645fc.
//
// Solidity: event StakeWithdrawn(address indexed sender, uint256 amount)
func (_IEdgeStakingPool *IEdgeStakingPoolFilterer) ParseStakeWithdrawn(log types.Log) (*IEdgeStakingPoolStakeWithdrawn, error) {
	event := new(IEdgeStakingPoolStakeWithdrawn)
	if err := _IEdgeStakingPool.contract.UnpackLog(event, "StakeWithdrawn", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IEdgeStakingPoolCreatorMetaData contains all meta data concerning the IEdgeStakingPoolCreator contract.
var IEdgeStakingPoolCreatorMetaData = &bind.MetaData{
	ABI: "[{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"indexed\":true,\"internalType\":\"bytes32\",\"name\":\"edgeId\",\"type\":\"bytes32\"}],\"name\":\"NewEdgeStakingPoolCreated\",\"type\":\"event\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"edgeId\",\"type\":\"bytes32\"}],\"name\":\"createPool\",\"outputs\":[{\"internalType\":\"contractIEdgeStakingPool\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[{\"internalType\":\"address\",\"name\":\"challengeManager\",\"type\":\"address\"},{\"internalType\":\"bytes32\",\"name\":\"edgeId\",\"type\":\"bytes32\"}],\"name\":\"getPool\",\"outputs\":[{\"internalType\":\"contractIEdgeStakingPool\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// IEdgeStakingPoolCreatorABI is the input ABI used to generate the binding from.
// Deprecated: Use IEdgeStakingPoolCreatorMetaData.ABI instead.
var IEdgeStakingPoolCreatorABI = IEdgeStakingPoolCreatorMetaData.ABI

// IEdgeStakingPoolCreator is an auto generated Go binding around an Ethereum contract.
type IEdgeStakingPoolCreator struct {
	IEdgeStakingPoolCreatorCaller     // Read-only binding to the contract
	IEdgeStakingPoolCreatorTransactor // Write-only binding to the contract
	IEdgeStakingPoolCreatorFilterer   // Log filterer for contract events
}

// IEdgeStakingPoolCreatorCaller is an auto generated read-only Go binding around an Ethereum contract.
type IEdgeStakingPoolCreatorCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IEdgeStakingPoolCreatorTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IEdgeStakingPoolCreatorTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IEdgeStakingPoolCreatorFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IEdgeStakingPoolCreatorFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IEdgeStakingPoolCreatorSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IEdgeStakingPoolCreatorSession struct {
	Contract     *IEdgeStakingPoolCreator // Generic contract binding to set the session for
	CallOpts     bind.CallOpts            // Call options to use throughout this session
	TransactOpts bind.TransactOpts        // Transaction auth options to use throughout this session
}

// IEdgeStakingPoolCreatorCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IEdgeStakingPoolCreatorCallerSession struct {
	Contract *IEdgeStakingPoolCreatorCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                  // Call options to use throughout this session
}

// IEdgeStakingPoolCreatorTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IEdgeStakingPoolCreatorTransactorSession struct {
	Contract     *IEdgeStakingPoolCreatorTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                  // Transaction auth options to use throughout this session
}

// IEdgeStakingPoolCreatorRaw is an auto generated low-level Go binding around an Ethereum contract.
type IEdgeStakingPoolCreatorRaw struct {
	Contract *IEdgeStakingPoolCreator // Generic contract binding to access the raw methods on
}

// IEdgeStakingPoolCreatorCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IEdgeStakingPoolCreatorCallerRaw struct {
	Contract *IEdgeStakingPoolCreatorCaller // Generic read-only contract binding to access the raw methods on
}

// IEdgeStakingPoolCreatorTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IEdgeStakingPoolCreatorTransactorRaw struct {
	Contract *IEdgeStakingPoolCreatorTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIEdgeStakingPoolCreator creates a new instance of IEdgeStakingPoolCreator, bound to a specific deployed contract.
func NewIEdgeStakingPoolCreator(address common.Address, backend bind.ContractBackend) (*IEdgeStakingPoolCreator, error) {
	contract, err := bindIEdgeStakingPoolCreator(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IEdgeStakingPoolCreator{IEdgeStakingPoolCreatorCaller: IEdgeStakingPoolCreatorCaller{contract: contract}, IEdgeStakingPoolCreatorTransactor: IEdgeStakingPoolCreatorTransactor{contract: contract}, IEdgeStakingPoolCreatorFilterer: IEdgeStakingPoolCreatorFilterer{contract: contract}}, nil
}

// NewIEdgeStakingPoolCreatorCaller creates a new read-only instance of IEdgeStakingPoolCreator, bound to a specific deployed contract.
func NewIEdgeStakingPoolCreatorCaller(address common.Address, caller bind.ContractCaller) (*IEdgeStakingPoolCreatorCaller, error) {
	contract, err := bindIEdgeStakingPoolCreator(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IEdgeStakingPoolCreatorCaller{contract: contract}, nil
}

// NewIEdgeStakingPoolCreatorTransactor creates a new write-only instance of IEdgeStakingPoolCreator, bound to a specific deployed contract.
func NewIEdgeStakingPoolCreatorTransactor(address common.Address, transactor bind.ContractTransactor) (*IEdgeStakingPoolCreatorTransactor, error) {
	contract, err := bindIEdgeStakingPoolCreator(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IEdgeStakingPoolCreatorTransactor{contract: contract}, nil
}

// NewIEdgeStakingPoolCreatorFilterer creates a new log filterer instance of IEdgeStakingPoolCreator, bound to a specific deployed contract.
func NewIEdgeStakingPoolCreatorFilterer(address common.Address, filterer bind.ContractFilterer) (*IEdgeStakingPoolCreatorFilterer, error) {
	contract, err := bindIEdgeStakingPoolCreator(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IEdgeStakingPoolCreatorFilterer{contract: contract}, nil
}

// bindIEdgeStakingPoolCreator binds a generic wrapper to an already deployed contract.
func bindIEdgeStakingPoolCreator(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IEdgeStakingPoolCreatorMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IEdgeStakingPoolCreator *IEdgeStakingPoolCreatorRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IEdgeStakingPoolCreator.Contract.IEdgeStakingPoolCreatorCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IEdgeStakingPoolCreator *IEdgeStakingPoolCreatorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IEdgeStakingPoolCreator.Contract.IEdgeStakingPoolCreatorTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IEdgeStakingPoolCreator *IEdgeStakingPoolCreatorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IEdgeStakingPoolCreator.Contract.IEdgeStakingPoolCreatorTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IEdgeStakingPoolCreator *IEdgeStakingPoolCreatorCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IEdgeStakingPoolCreator.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IEdgeStakingPoolCreator *IEdgeStakingPoolCreatorTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IEdgeStakingPoolCreator.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IEdgeStakingPoolCreator *IEdgeStakingPoolCreatorTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IEdgeStakingPoolCreator.Contract.contract.Transact(opts, method, params...)
}

// GetPool is a free data retrieval call binding the contract method 0xdc082ad3.
//
// Solidity: function getPool(address challengeManager, bytes32 edgeId) view returns(address)
func (_IEdgeStakingPoolCreator *IEdgeStakingPoolCreatorCaller) GetPool(opts *bind.CallOpts, challengeManager common.Address, edgeId [32]byte) (common.Address, error) {
	var out []interface{}
	err := _IEdgeStakingPoolCreator.contract.Call(opts, &out, "getPool", challengeManager, edgeId)

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// GetPool is a free data retrieval call binding the contract method 0xdc082ad3.
//
// Solidity: function getPool(address challengeManager, bytes32 edgeId) view returns(address)
func (_IEdgeStakingPoolCreator *IEdgeStakingPoolCreatorSession) GetPool(challengeManager common.Address, edgeId [32]byte) (common.Address, error) {
	return _IEdgeStakingPoolCreator.Contract.GetPool(&_IEdgeStakingPoolCreator.CallOpts, challengeManager, edgeId)
}

// GetPool is a free data retrieval call binding the contract method 0xdc082ad3.
//
// Solidity: function getPool(address challengeManager, bytes32 edgeId) view returns(address)
func (_IEdgeStakingPoolCreator *IEdgeStakingPoolCreatorCallerSession) GetPool(challengeManager common.Address, edgeId [32]byte) (common.Address, error) {
	return _IEdgeStakingPoolCreator.Contract.GetPool(&_IEdgeStakingPoolCreator.CallOpts, challengeManager, edgeId)
}

// CreatePool is a paid mutator transaction binding the contract method 0x9b505aa1.
//
// Solidity: function createPool(address challengeManager, bytes32 edgeId) returns(address)
func (_IEdgeStakingPoolCreator *IEdgeStakingPoolCreatorTransactor) CreatePool(opts *bind.TransactOpts, challengeManager common.Address, edgeId [32]byte) (*types.Transaction, error) {
	return _IEdgeStakingPoolCreator.contract.Transact(opts, "createPool", challengeManager, edgeId)
}

// CreatePool is a paid mutator transaction binding the contract method 0x9b505aa1.
//
// Solidity: function createPool(address challengeManager, bytes32 edgeId) returns(address)
func (_IEdgeStakingPoolCreator *IEdgeStakingPoolCreatorSession) CreatePool(challengeManager common.Address, edgeId [32]byte) (*types.Transaction, error) {
	return _IEdgeStakingPoolCreator.Contract.CreatePool(&_IEdgeStakingPoolCreator.TransactOpts, challengeManager, edgeId)
}

// CreatePool is a paid mutator transaction binding the contract method 0x9b505aa1.
//
// Solidity: function createPool(address challengeManager, bytes32 edgeId) returns(address)
func (_IEdgeStakingPoolCreator *IEdgeStakingPoolCreatorTransactorSession) CreatePool(challengeManager common.Address, edgeId [32]byte) (*types.Transaction, error) {
	return _IEdgeStakingPoolCreator.Contract.CreatePool(&_IEdgeStakingPoolCreator.TransactOpts, challengeManager, edgeId)
}

// IEdgeStakingPoolCreatorNewEdgeStakingPoolCreatedIterator is returned from FilterNewEdgeStakingPoolCreated and is used to iterate over the raw logs and unpacked data for NewEdgeStakingPoolCreated events raised by the IEdgeStakingPoolCreator contract.
type IEdgeStakingPoolCreatorNewEdgeStakingPoolCreatedIterator struct {
	Event *IEdgeStakingPoolCreatorNewEdgeStakingPoolCreated // Event containing the contract specifics and raw log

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
func (it *IEdgeStakingPoolCreatorNewEdgeStakingPoolCreatedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IEdgeStakingPoolCreatorNewEdgeStakingPoolCreated)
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
		it.Event = new(IEdgeStakingPoolCreatorNewEdgeStakingPoolCreated)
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
func (it *IEdgeStakingPoolCreatorNewEdgeStakingPoolCreatedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IEdgeStakingPoolCreatorNewEdgeStakingPoolCreatedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IEdgeStakingPoolCreatorNewEdgeStakingPoolCreated represents a NewEdgeStakingPoolCreated event raised by the IEdgeStakingPoolCreator contract.
type IEdgeStakingPoolCreatorNewEdgeStakingPoolCreated struct {
	ChallengeManager common.Address
	EdgeId           [32]byte
	Raw              types.Log // Blockchain specific contextual infos
}

// FilterNewEdgeStakingPoolCreated is a free log retrieval operation binding the contract event 0x15e71db3d71eb3b7985105d763101e1d6c1c491ab3e6a0d682558c12cc0bb8d6.
//
// Solidity: event NewEdgeStakingPoolCreated(address indexed challengeManager, bytes32 indexed edgeId)
func (_IEdgeStakingPoolCreator *IEdgeStakingPoolCreatorFilterer) FilterNewEdgeStakingPoolCreated(opts *bind.FilterOpts, challengeManager []common.Address, edgeId [][32]byte) (*IEdgeStakingPoolCreatorNewEdgeStakingPoolCreatedIterator, error) {

	var challengeManagerRule []interface{}
	for _, challengeManagerItem := range challengeManager {
		challengeManagerRule = append(challengeManagerRule, challengeManagerItem)
	}
	var edgeIdRule []interface{}
	for _, edgeIdItem := range edgeId {
		edgeIdRule = append(edgeIdRule, edgeIdItem)
	}

	logs, sub, err := _IEdgeStakingPoolCreator.contract.FilterLogs(opts, "NewEdgeStakingPoolCreated", challengeManagerRule, edgeIdRule)
	if err != nil {
		return nil, err
	}
	return &IEdgeStakingPoolCreatorNewEdgeStakingPoolCreatedIterator{contract: _IEdgeStakingPoolCreator.contract, event: "NewEdgeStakingPoolCreated", logs: logs, sub: sub}, nil
}

// WatchNewEdgeStakingPoolCreated is a free log subscription operation binding the contract event 0x15e71db3d71eb3b7985105d763101e1d6c1c491ab3e6a0d682558c12cc0bb8d6.
//
// Solidity: event NewEdgeStakingPoolCreated(address indexed challengeManager, bytes32 indexed edgeId)
func (_IEdgeStakingPoolCreator *IEdgeStakingPoolCreatorFilterer) WatchNewEdgeStakingPoolCreated(opts *bind.WatchOpts, sink chan<- *IEdgeStakingPoolCreatorNewEdgeStakingPoolCreated, challengeManager []common.Address, edgeId [][32]byte) (event.Subscription, error) {

	var challengeManagerRule []interface{}
	for _, challengeManagerItem := range challengeManager {
		challengeManagerRule = append(challengeManagerRule, challengeManagerItem)
	}
	var edgeIdRule []interface{}
	for _, edgeIdItem := range edgeId {
		edgeIdRule = append(edgeIdRule, edgeIdItem)
	}

	logs, sub, err := _IEdgeStakingPoolCreator.contract.WatchLogs(opts, "NewEdgeStakingPoolCreated", challengeManagerRule, edgeIdRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IEdgeStakingPoolCreatorNewEdgeStakingPoolCreated)
				if err := _IEdgeStakingPoolCreator.contract.UnpackLog(event, "NewEdgeStakingPoolCreated", log); err != nil {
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

// ParseNewEdgeStakingPoolCreated is a log parse operation binding the contract event 0x15e71db3d71eb3b7985105d763101e1d6c1c491ab3e6a0d682558c12cc0bb8d6.
//
// Solidity: event NewEdgeStakingPoolCreated(address indexed challengeManager, bytes32 indexed edgeId)
func (_IEdgeStakingPoolCreator *IEdgeStakingPoolCreatorFilterer) ParseNewEdgeStakingPoolCreated(log types.Log) (*IEdgeStakingPoolCreatorNewEdgeStakingPoolCreated, error) {
	event := new(IEdgeStakingPoolCreatorNewEdgeStakingPoolCreated)
	if err := _IEdgeStakingPoolCreator.contract.UnpackLog(event, "NewEdgeStakingPoolCreated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
