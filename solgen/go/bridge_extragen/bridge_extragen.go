// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package bridge_extragen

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

// ERC20MigrationOutboxMetaData contains all meta data concerning the ERC20MigrationOutbox contract.
var ERC20MigrationOutboxMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[{\"internalType\":\"contractIERC20Bridge\",\"name\":\"_bridge\",\"type\":\"address\"},{\"internalType\":\"address\",\"name\":\"_destination\",\"type\":\"address\"}],\"stateMutability\":\"nonpayable\",\"type\":\"constructor\"},{\"inputs\":[],\"name\":\"InvalidDestination\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"returndata\",\"type\":\"bytes\"}],\"name\":\"MigrationFailed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NoBalanceToMigrate\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"destination\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"CollateralMigrated\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"bridge\",\"outputs\":[{\"internalType\":\"contractIERC20Bridge\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"destination\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"migrate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"nativeToken\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
	Bin: "0x60e060405234801561001057600080fd5b506040516106cd3803806106cd83398101604081905261002f916100f7565b6001600160a01b0381166100565760405163ac6b05f560e01b815260040160405180910390fd5b6001600160a01b03808316608081905290821660c05260408051631c2eb17b60e31b8152905163e1758bd8916004808201926020929091908290030181865afa1580156100a7573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906100cb9190610131565b6001600160a01b031660a052506101559050565b6001600160a01b03811681146100f457600080fd5b50565b6000806040838503121561010a57600080fd5b8251610115816100df565b6020840151909250610126816100df565b809150509250929050565b60006020828403121561014357600080fd5b815161014e816100df565b9392505050565b60805160a05160c0516105296101a460003960008181606001528181610247015261034201526000818160b0015261016101526000818160d701528181610136015261028901526105296000f3fe608060405234801561001057600080fd5b506004361061004c5760003560e01c80638fd3ab8014610051578063b269681d1461005b578063e1758bd8146100ab578063e78cea92146100d2575b600080fd5b6100596100f9565b005b6100827f000000000000000000000000000000000000000000000000000000000000000081565b60405173ffffffffffffffffffffffffffffffffffffffff909116815260200160405180910390f35b6100827f000000000000000000000000000000000000000000000000000000000000000081565b6100827f000000000000000000000000000000000000000000000000000000000000000081565b6040517f70a0823100000000000000000000000000000000000000000000000000000000815273ffffffffffffffffffffffffffffffffffffffff7f0000000000000000000000000000000000000000000000000000000000000000811660048301526000917f0000000000000000000000000000000000000000000000000000000000000000909116906370a0823190602401602060405180830381865afa1580156101aa573d6000803e3d6000fd5b505050506040513d601f19601f820116820180604052508101906101ce91906103b5565b90508060000361020a576040517f55fd3ea500000000000000000000000000000000000000000000000000000000815260040160405180910390fd5b6040517f9e5d4c4900000000000000000000000000000000000000000000000000000000815273ffffffffffffffffffffffffffffffffffffffff7f00000000000000000000000000000000000000000000000000000000000000008116600483015260248201839052606060448301526000606483018190529182917f00000000000000000000000000000000000000000000000000000000000000001690639e5d4c49906084016000604051808303816000875af11580156102d2573d6000803e3d6000fd5b505050506040513d6000823e601f3d908101601f191682016040526102fa9190810190610421565b915091508161034057806040517f56d3a10e00000000000000000000000000000000000000000000000000000000815260040161033791906104e9565b60405180910390fd5b7f000000000000000000000000000000000000000000000000000000000000000073ffffffffffffffffffffffffffffffffffffffff167f1368d2e52803cc941bb2f4a966f4040f00dd7d6483d7a924da121f7df2b20b26846040516103a891815260200190565b60405180910390a2505050565b6000602082840312156103c757600080fd5b5051919050565b7f4e487b7100000000000000000000000000000000000000000000000000000000600052604160045260246000fd5b60005b83811015610418578181015183820152602001610400565b50506000910152565b6000806040838503121561043457600080fd5b8251801515811461044457600080fd5b602084015190925067ffffffffffffffff8082111561046257600080fd5b818501915085601f83011261047657600080fd5b815181811115610488576104886103ce565b604051601f8201601f19908116603f011681019083821181831017156104b0576104b06103ce565b816040528281528860208487010111156104c957600080fd5b6104da8360208301602088016103fd565b80955050505050509250929050565b60208152600082518060208401526105088160408501602087016103fd565b601f01601f1916919091016040019291505056fea164736f6c6343000811000a",
}

// ERC20MigrationOutboxABI is the input ABI used to generate the binding from.
// Deprecated: Use ERC20MigrationOutboxMetaData.ABI instead.
var ERC20MigrationOutboxABI = ERC20MigrationOutboxMetaData.ABI

// ERC20MigrationOutboxBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use ERC20MigrationOutboxMetaData.Bin instead.
var ERC20MigrationOutboxBin = ERC20MigrationOutboxMetaData.Bin

// DeployERC20MigrationOutbox deploys a new Ethereum contract, binding an instance of ERC20MigrationOutbox to it.
func DeployERC20MigrationOutbox(auth *bind.TransactOpts, backend bind.ContractBackend, _bridge common.Address, _destination common.Address) (common.Address, *types.Transaction, *ERC20MigrationOutbox, error) {
	parsed, err := ERC20MigrationOutboxMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(ERC20MigrationOutboxBin), backend, _bridge, _destination)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &ERC20MigrationOutbox{ERC20MigrationOutboxCaller: ERC20MigrationOutboxCaller{contract: contract}, ERC20MigrationOutboxTransactor: ERC20MigrationOutboxTransactor{contract: contract}, ERC20MigrationOutboxFilterer: ERC20MigrationOutboxFilterer{contract: contract}}, nil
}

// ERC20MigrationOutbox is an auto generated Go binding around an Ethereum contract.
type ERC20MigrationOutbox struct {
	ERC20MigrationOutboxCaller     // Read-only binding to the contract
	ERC20MigrationOutboxTransactor // Write-only binding to the contract
	ERC20MigrationOutboxFilterer   // Log filterer for contract events
}

// ERC20MigrationOutboxCaller is an auto generated read-only Go binding around an Ethereum contract.
type ERC20MigrationOutboxCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ERC20MigrationOutboxTransactor is an auto generated write-only Go binding around an Ethereum contract.
type ERC20MigrationOutboxTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ERC20MigrationOutboxFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type ERC20MigrationOutboxFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// ERC20MigrationOutboxSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type ERC20MigrationOutboxSession struct {
	Contract     *ERC20MigrationOutbox // Generic contract binding to set the session for
	CallOpts     bind.CallOpts         // Call options to use throughout this session
	TransactOpts bind.TransactOpts     // Transaction auth options to use throughout this session
}

// ERC20MigrationOutboxCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type ERC20MigrationOutboxCallerSession struct {
	Contract *ERC20MigrationOutboxCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts               // Call options to use throughout this session
}

// ERC20MigrationOutboxTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type ERC20MigrationOutboxTransactorSession struct {
	Contract     *ERC20MigrationOutboxTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts               // Transaction auth options to use throughout this session
}

// ERC20MigrationOutboxRaw is an auto generated low-level Go binding around an Ethereum contract.
type ERC20MigrationOutboxRaw struct {
	Contract *ERC20MigrationOutbox // Generic contract binding to access the raw methods on
}

// ERC20MigrationOutboxCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type ERC20MigrationOutboxCallerRaw struct {
	Contract *ERC20MigrationOutboxCaller // Generic read-only contract binding to access the raw methods on
}

// ERC20MigrationOutboxTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type ERC20MigrationOutboxTransactorRaw struct {
	Contract *ERC20MigrationOutboxTransactor // Generic write-only contract binding to access the raw methods on
}

// NewERC20MigrationOutbox creates a new instance of ERC20MigrationOutbox, bound to a specific deployed contract.
func NewERC20MigrationOutbox(address common.Address, backend bind.ContractBackend) (*ERC20MigrationOutbox, error) {
	contract, err := bindERC20MigrationOutbox(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &ERC20MigrationOutbox{ERC20MigrationOutboxCaller: ERC20MigrationOutboxCaller{contract: contract}, ERC20MigrationOutboxTransactor: ERC20MigrationOutboxTransactor{contract: contract}, ERC20MigrationOutboxFilterer: ERC20MigrationOutboxFilterer{contract: contract}}, nil
}

// NewERC20MigrationOutboxCaller creates a new read-only instance of ERC20MigrationOutbox, bound to a specific deployed contract.
func NewERC20MigrationOutboxCaller(address common.Address, caller bind.ContractCaller) (*ERC20MigrationOutboxCaller, error) {
	contract, err := bindERC20MigrationOutbox(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &ERC20MigrationOutboxCaller{contract: contract}, nil
}

// NewERC20MigrationOutboxTransactor creates a new write-only instance of ERC20MigrationOutbox, bound to a specific deployed contract.
func NewERC20MigrationOutboxTransactor(address common.Address, transactor bind.ContractTransactor) (*ERC20MigrationOutboxTransactor, error) {
	contract, err := bindERC20MigrationOutbox(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &ERC20MigrationOutboxTransactor{contract: contract}, nil
}

// NewERC20MigrationOutboxFilterer creates a new log filterer instance of ERC20MigrationOutbox, bound to a specific deployed contract.
func NewERC20MigrationOutboxFilterer(address common.Address, filterer bind.ContractFilterer) (*ERC20MigrationOutboxFilterer, error) {
	contract, err := bindERC20MigrationOutbox(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &ERC20MigrationOutboxFilterer{contract: contract}, nil
}

// bindERC20MigrationOutbox binds a generic wrapper to an already deployed contract.
func bindERC20MigrationOutbox(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := ERC20MigrationOutboxMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ERC20MigrationOutbox *ERC20MigrationOutboxRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ERC20MigrationOutbox.Contract.ERC20MigrationOutboxCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ERC20MigrationOutbox *ERC20MigrationOutboxRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ERC20MigrationOutbox.Contract.ERC20MigrationOutboxTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ERC20MigrationOutbox *ERC20MigrationOutboxRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ERC20MigrationOutbox.Contract.ERC20MigrationOutboxTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_ERC20MigrationOutbox *ERC20MigrationOutboxCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _ERC20MigrationOutbox.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_ERC20MigrationOutbox *ERC20MigrationOutboxTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ERC20MigrationOutbox.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_ERC20MigrationOutbox *ERC20MigrationOutboxTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _ERC20MigrationOutbox.Contract.contract.Transact(opts, method, params...)
}

// Bridge is a free data retrieval call binding the contract method 0xe78cea92.
//
// Solidity: function bridge() view returns(address)
func (_ERC20MigrationOutbox *ERC20MigrationOutboxCaller) Bridge(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ERC20MigrationOutbox.contract.Call(opts, &out, "bridge")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Bridge is a free data retrieval call binding the contract method 0xe78cea92.
//
// Solidity: function bridge() view returns(address)
func (_ERC20MigrationOutbox *ERC20MigrationOutboxSession) Bridge() (common.Address, error) {
	return _ERC20MigrationOutbox.Contract.Bridge(&_ERC20MigrationOutbox.CallOpts)
}

// Bridge is a free data retrieval call binding the contract method 0xe78cea92.
//
// Solidity: function bridge() view returns(address)
func (_ERC20MigrationOutbox *ERC20MigrationOutboxCallerSession) Bridge() (common.Address, error) {
	return _ERC20MigrationOutbox.Contract.Bridge(&_ERC20MigrationOutbox.CallOpts)
}

// Destination is a free data retrieval call binding the contract method 0xb269681d.
//
// Solidity: function destination() view returns(address)
func (_ERC20MigrationOutbox *ERC20MigrationOutboxCaller) Destination(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ERC20MigrationOutbox.contract.Call(opts, &out, "destination")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Destination is a free data retrieval call binding the contract method 0xb269681d.
//
// Solidity: function destination() view returns(address)
func (_ERC20MigrationOutbox *ERC20MigrationOutboxSession) Destination() (common.Address, error) {
	return _ERC20MigrationOutbox.Contract.Destination(&_ERC20MigrationOutbox.CallOpts)
}

// Destination is a free data retrieval call binding the contract method 0xb269681d.
//
// Solidity: function destination() view returns(address)
func (_ERC20MigrationOutbox *ERC20MigrationOutboxCallerSession) Destination() (common.Address, error) {
	return _ERC20MigrationOutbox.Contract.Destination(&_ERC20MigrationOutbox.CallOpts)
}

// NativeToken is a free data retrieval call binding the contract method 0xe1758bd8.
//
// Solidity: function nativeToken() view returns(address)
func (_ERC20MigrationOutbox *ERC20MigrationOutboxCaller) NativeToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _ERC20MigrationOutbox.contract.Call(opts, &out, "nativeToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// NativeToken is a free data retrieval call binding the contract method 0xe1758bd8.
//
// Solidity: function nativeToken() view returns(address)
func (_ERC20MigrationOutbox *ERC20MigrationOutboxSession) NativeToken() (common.Address, error) {
	return _ERC20MigrationOutbox.Contract.NativeToken(&_ERC20MigrationOutbox.CallOpts)
}

// NativeToken is a free data retrieval call binding the contract method 0xe1758bd8.
//
// Solidity: function nativeToken() view returns(address)
func (_ERC20MigrationOutbox *ERC20MigrationOutboxCallerSession) NativeToken() (common.Address, error) {
	return _ERC20MigrationOutbox.Contract.NativeToken(&_ERC20MigrationOutbox.CallOpts)
}

// Migrate is a paid mutator transaction binding the contract method 0x8fd3ab80.
//
// Solidity: function migrate() returns()
func (_ERC20MigrationOutbox *ERC20MigrationOutboxTransactor) Migrate(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _ERC20MigrationOutbox.contract.Transact(opts, "migrate")
}

// Migrate is a paid mutator transaction binding the contract method 0x8fd3ab80.
//
// Solidity: function migrate() returns()
func (_ERC20MigrationOutbox *ERC20MigrationOutboxSession) Migrate() (*types.Transaction, error) {
	return _ERC20MigrationOutbox.Contract.Migrate(&_ERC20MigrationOutbox.TransactOpts)
}

// Migrate is a paid mutator transaction binding the contract method 0x8fd3ab80.
//
// Solidity: function migrate() returns()
func (_ERC20MigrationOutbox *ERC20MigrationOutboxTransactorSession) Migrate() (*types.Transaction, error) {
	return _ERC20MigrationOutbox.Contract.Migrate(&_ERC20MigrationOutbox.TransactOpts)
}

// ERC20MigrationOutboxCollateralMigratedIterator is returned from FilterCollateralMigrated and is used to iterate over the raw logs and unpacked data for CollateralMigrated events raised by the ERC20MigrationOutbox contract.
type ERC20MigrationOutboxCollateralMigratedIterator struct {
	Event *ERC20MigrationOutboxCollateralMigrated // Event containing the contract specifics and raw log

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
func (it *ERC20MigrationOutboxCollateralMigratedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(ERC20MigrationOutboxCollateralMigrated)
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
		it.Event = new(ERC20MigrationOutboxCollateralMigrated)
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
func (it *ERC20MigrationOutboxCollateralMigratedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *ERC20MigrationOutboxCollateralMigratedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// ERC20MigrationOutboxCollateralMigrated represents a CollateralMigrated event raised by the ERC20MigrationOutbox contract.
type ERC20MigrationOutboxCollateralMigrated struct {
	Destination common.Address
	Amount      *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterCollateralMigrated is a free log retrieval operation binding the contract event 0x1368d2e52803cc941bb2f4a966f4040f00dd7d6483d7a924da121f7df2b20b26.
//
// Solidity: event CollateralMigrated(address indexed destination, uint256 amount)
func (_ERC20MigrationOutbox *ERC20MigrationOutboxFilterer) FilterCollateralMigrated(opts *bind.FilterOpts, destination []common.Address) (*ERC20MigrationOutboxCollateralMigratedIterator, error) {

	var destinationRule []interface{}
	for _, destinationItem := range destination {
		destinationRule = append(destinationRule, destinationItem)
	}

	logs, sub, err := _ERC20MigrationOutbox.contract.FilterLogs(opts, "CollateralMigrated", destinationRule)
	if err != nil {
		return nil, err
	}
	return &ERC20MigrationOutboxCollateralMigratedIterator{contract: _ERC20MigrationOutbox.contract, event: "CollateralMigrated", logs: logs, sub: sub}, nil
}

// WatchCollateralMigrated is a free log subscription operation binding the contract event 0x1368d2e52803cc941bb2f4a966f4040f00dd7d6483d7a924da121f7df2b20b26.
//
// Solidity: event CollateralMigrated(address indexed destination, uint256 amount)
func (_ERC20MigrationOutbox *ERC20MigrationOutboxFilterer) WatchCollateralMigrated(opts *bind.WatchOpts, sink chan<- *ERC20MigrationOutboxCollateralMigrated, destination []common.Address) (event.Subscription, error) {

	var destinationRule []interface{}
	for _, destinationItem := range destination {
		destinationRule = append(destinationRule, destinationItem)
	}

	logs, sub, err := _ERC20MigrationOutbox.contract.WatchLogs(opts, "CollateralMigrated", destinationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(ERC20MigrationOutboxCollateralMigrated)
				if err := _ERC20MigrationOutbox.contract.UnpackLog(event, "CollateralMigrated", log); err != nil {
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

// ParseCollateralMigrated is a log parse operation binding the contract event 0x1368d2e52803cc941bb2f4a966f4040f00dd7d6483d7a924da121f7df2b20b26.
//
// Solidity: event CollateralMigrated(address indexed destination, uint256 amount)
func (_ERC20MigrationOutbox *ERC20MigrationOutboxFilterer) ParseCollateralMigrated(log types.Log) (*ERC20MigrationOutboxCollateralMigrated, error) {
	event := new(ERC20MigrationOutboxCollateralMigrated)
	if err := _ERC20MigrationOutbox.contract.UnpackLog(event, "CollateralMigrated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// IERC20MigrationOutboxMetaData contains all meta data concerning the IERC20MigrationOutbox contract.
var IERC20MigrationOutboxMetaData = &bind.MetaData{
	ABI: "[{\"inputs\":[],\"name\":\"InvalidDestination\",\"type\":\"error\"},{\"inputs\":[{\"internalType\":\"bytes\",\"name\":\"returndata\",\"type\":\"bytes\"}],\"name\":\"MigrationFailed\",\"type\":\"error\"},{\"inputs\":[],\"name\":\"NoBalanceToMigrate\",\"type\":\"error\"},{\"anonymous\":false,\"inputs\":[{\"indexed\":true,\"internalType\":\"address\",\"name\":\"destination\",\"type\":\"address\"},{\"indexed\":false,\"internalType\":\"uint256\",\"name\":\"amount\",\"type\":\"uint256\"}],\"name\":\"CollateralMigrated\",\"type\":\"event\"},{\"inputs\":[],\"name\":\"bridge\",\"outputs\":[{\"internalType\":\"contractIERC20Bridge\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"destination\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"migrate\",\"outputs\":[],\"stateMutability\":\"nonpayable\",\"type\":\"function\"},{\"inputs\":[],\"name\":\"nativeToken\",\"outputs\":[{\"internalType\":\"address\",\"name\":\"\",\"type\":\"address\"}],\"stateMutability\":\"view\",\"type\":\"function\"}]",
}

// IERC20MigrationOutboxABI is the input ABI used to generate the binding from.
// Deprecated: Use IERC20MigrationOutboxMetaData.ABI instead.
var IERC20MigrationOutboxABI = IERC20MigrationOutboxMetaData.ABI

// IERC20MigrationOutbox is an auto generated Go binding around an Ethereum contract.
type IERC20MigrationOutbox struct {
	IERC20MigrationOutboxCaller     // Read-only binding to the contract
	IERC20MigrationOutboxTransactor // Write-only binding to the contract
	IERC20MigrationOutboxFilterer   // Log filterer for contract events
}

// IERC20MigrationOutboxCaller is an auto generated read-only Go binding around an Ethereum contract.
type IERC20MigrationOutboxCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IERC20MigrationOutboxTransactor is an auto generated write-only Go binding around an Ethereum contract.
type IERC20MigrationOutboxTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IERC20MigrationOutboxFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type IERC20MigrationOutboxFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// IERC20MigrationOutboxSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type IERC20MigrationOutboxSession struct {
	Contract     *IERC20MigrationOutbox // Generic contract binding to set the session for
	CallOpts     bind.CallOpts          // Call options to use throughout this session
	TransactOpts bind.TransactOpts      // Transaction auth options to use throughout this session
}

// IERC20MigrationOutboxCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type IERC20MigrationOutboxCallerSession struct {
	Contract *IERC20MigrationOutboxCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                // Call options to use throughout this session
}

// IERC20MigrationOutboxTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type IERC20MigrationOutboxTransactorSession struct {
	Contract     *IERC20MigrationOutboxTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                // Transaction auth options to use throughout this session
}

// IERC20MigrationOutboxRaw is an auto generated low-level Go binding around an Ethereum contract.
type IERC20MigrationOutboxRaw struct {
	Contract *IERC20MigrationOutbox // Generic contract binding to access the raw methods on
}

// IERC20MigrationOutboxCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type IERC20MigrationOutboxCallerRaw struct {
	Contract *IERC20MigrationOutboxCaller // Generic read-only contract binding to access the raw methods on
}

// IERC20MigrationOutboxTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type IERC20MigrationOutboxTransactorRaw struct {
	Contract *IERC20MigrationOutboxTransactor // Generic write-only contract binding to access the raw methods on
}

// NewIERC20MigrationOutbox creates a new instance of IERC20MigrationOutbox, bound to a specific deployed contract.
func NewIERC20MigrationOutbox(address common.Address, backend bind.ContractBackend) (*IERC20MigrationOutbox, error) {
	contract, err := bindIERC20MigrationOutbox(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &IERC20MigrationOutbox{IERC20MigrationOutboxCaller: IERC20MigrationOutboxCaller{contract: contract}, IERC20MigrationOutboxTransactor: IERC20MigrationOutboxTransactor{contract: contract}, IERC20MigrationOutboxFilterer: IERC20MigrationOutboxFilterer{contract: contract}}, nil
}

// NewIERC20MigrationOutboxCaller creates a new read-only instance of IERC20MigrationOutbox, bound to a specific deployed contract.
func NewIERC20MigrationOutboxCaller(address common.Address, caller bind.ContractCaller) (*IERC20MigrationOutboxCaller, error) {
	contract, err := bindIERC20MigrationOutbox(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &IERC20MigrationOutboxCaller{contract: contract}, nil
}

// NewIERC20MigrationOutboxTransactor creates a new write-only instance of IERC20MigrationOutbox, bound to a specific deployed contract.
func NewIERC20MigrationOutboxTransactor(address common.Address, transactor bind.ContractTransactor) (*IERC20MigrationOutboxTransactor, error) {
	contract, err := bindIERC20MigrationOutbox(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &IERC20MigrationOutboxTransactor{contract: contract}, nil
}

// NewIERC20MigrationOutboxFilterer creates a new log filterer instance of IERC20MigrationOutbox, bound to a specific deployed contract.
func NewIERC20MigrationOutboxFilterer(address common.Address, filterer bind.ContractFilterer) (*IERC20MigrationOutboxFilterer, error) {
	contract, err := bindIERC20MigrationOutbox(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &IERC20MigrationOutboxFilterer{contract: contract}, nil
}

// bindIERC20MigrationOutbox binds a generic wrapper to an already deployed contract.
func bindIERC20MigrationOutbox(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := IERC20MigrationOutboxMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IERC20MigrationOutbox *IERC20MigrationOutboxRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IERC20MigrationOutbox.Contract.IERC20MigrationOutboxCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IERC20MigrationOutbox *IERC20MigrationOutboxRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IERC20MigrationOutbox.Contract.IERC20MigrationOutboxTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IERC20MigrationOutbox *IERC20MigrationOutboxRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IERC20MigrationOutbox.Contract.IERC20MigrationOutboxTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_IERC20MigrationOutbox *IERC20MigrationOutboxCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _IERC20MigrationOutbox.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_IERC20MigrationOutbox *IERC20MigrationOutboxTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IERC20MigrationOutbox.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_IERC20MigrationOutbox *IERC20MigrationOutboxTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _IERC20MigrationOutbox.Contract.contract.Transact(opts, method, params...)
}

// Bridge is a free data retrieval call binding the contract method 0xe78cea92.
//
// Solidity: function bridge() view returns(address)
func (_IERC20MigrationOutbox *IERC20MigrationOutboxCaller) Bridge(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _IERC20MigrationOutbox.contract.Call(opts, &out, "bridge")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Bridge is a free data retrieval call binding the contract method 0xe78cea92.
//
// Solidity: function bridge() view returns(address)
func (_IERC20MigrationOutbox *IERC20MigrationOutboxSession) Bridge() (common.Address, error) {
	return _IERC20MigrationOutbox.Contract.Bridge(&_IERC20MigrationOutbox.CallOpts)
}

// Bridge is a free data retrieval call binding the contract method 0xe78cea92.
//
// Solidity: function bridge() view returns(address)
func (_IERC20MigrationOutbox *IERC20MigrationOutboxCallerSession) Bridge() (common.Address, error) {
	return _IERC20MigrationOutbox.Contract.Bridge(&_IERC20MigrationOutbox.CallOpts)
}

// Destination is a free data retrieval call binding the contract method 0xb269681d.
//
// Solidity: function destination() view returns(address)
func (_IERC20MigrationOutbox *IERC20MigrationOutboxCaller) Destination(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _IERC20MigrationOutbox.contract.Call(opts, &out, "destination")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Destination is a free data retrieval call binding the contract method 0xb269681d.
//
// Solidity: function destination() view returns(address)
func (_IERC20MigrationOutbox *IERC20MigrationOutboxSession) Destination() (common.Address, error) {
	return _IERC20MigrationOutbox.Contract.Destination(&_IERC20MigrationOutbox.CallOpts)
}

// Destination is a free data retrieval call binding the contract method 0xb269681d.
//
// Solidity: function destination() view returns(address)
func (_IERC20MigrationOutbox *IERC20MigrationOutboxCallerSession) Destination() (common.Address, error) {
	return _IERC20MigrationOutbox.Contract.Destination(&_IERC20MigrationOutbox.CallOpts)
}

// NativeToken is a free data retrieval call binding the contract method 0xe1758bd8.
//
// Solidity: function nativeToken() view returns(address)
func (_IERC20MigrationOutbox *IERC20MigrationOutboxCaller) NativeToken(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _IERC20MigrationOutbox.contract.Call(opts, &out, "nativeToken")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// NativeToken is a free data retrieval call binding the contract method 0xe1758bd8.
//
// Solidity: function nativeToken() view returns(address)
func (_IERC20MigrationOutbox *IERC20MigrationOutboxSession) NativeToken() (common.Address, error) {
	return _IERC20MigrationOutbox.Contract.NativeToken(&_IERC20MigrationOutbox.CallOpts)
}

// NativeToken is a free data retrieval call binding the contract method 0xe1758bd8.
//
// Solidity: function nativeToken() view returns(address)
func (_IERC20MigrationOutbox *IERC20MigrationOutboxCallerSession) NativeToken() (common.Address, error) {
	return _IERC20MigrationOutbox.Contract.NativeToken(&_IERC20MigrationOutbox.CallOpts)
}

// Migrate is a paid mutator transaction binding the contract method 0x8fd3ab80.
//
// Solidity: function migrate() returns()
func (_IERC20MigrationOutbox *IERC20MigrationOutboxTransactor) Migrate(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _IERC20MigrationOutbox.contract.Transact(opts, "migrate")
}

// Migrate is a paid mutator transaction binding the contract method 0x8fd3ab80.
//
// Solidity: function migrate() returns()
func (_IERC20MigrationOutbox *IERC20MigrationOutboxSession) Migrate() (*types.Transaction, error) {
	return _IERC20MigrationOutbox.Contract.Migrate(&_IERC20MigrationOutbox.TransactOpts)
}

// Migrate is a paid mutator transaction binding the contract method 0x8fd3ab80.
//
// Solidity: function migrate() returns()
func (_IERC20MigrationOutbox *IERC20MigrationOutboxTransactorSession) Migrate() (*types.Transaction, error) {
	return _IERC20MigrationOutbox.Contract.Migrate(&_IERC20MigrationOutbox.TransactOpts)
}

// IERC20MigrationOutboxCollateralMigratedIterator is returned from FilterCollateralMigrated and is used to iterate over the raw logs and unpacked data for CollateralMigrated events raised by the IERC20MigrationOutbox contract.
type IERC20MigrationOutboxCollateralMigratedIterator struct {
	Event *IERC20MigrationOutboxCollateralMigrated // Event containing the contract specifics and raw log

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
func (it *IERC20MigrationOutboxCollateralMigratedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(IERC20MigrationOutboxCollateralMigrated)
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
		it.Event = new(IERC20MigrationOutboxCollateralMigrated)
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
func (it *IERC20MigrationOutboxCollateralMigratedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *IERC20MigrationOutboxCollateralMigratedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// IERC20MigrationOutboxCollateralMigrated represents a CollateralMigrated event raised by the IERC20MigrationOutbox contract.
type IERC20MigrationOutboxCollateralMigrated struct {
	Destination common.Address
	Amount      *big.Int
	Raw         types.Log // Blockchain specific contextual infos
}

// FilterCollateralMigrated is a free log retrieval operation binding the contract event 0x1368d2e52803cc941bb2f4a966f4040f00dd7d6483d7a924da121f7df2b20b26.
//
// Solidity: event CollateralMigrated(address indexed destination, uint256 amount)
func (_IERC20MigrationOutbox *IERC20MigrationOutboxFilterer) FilterCollateralMigrated(opts *bind.FilterOpts, destination []common.Address) (*IERC20MigrationOutboxCollateralMigratedIterator, error) {

	var destinationRule []interface{}
	for _, destinationItem := range destination {
		destinationRule = append(destinationRule, destinationItem)
	}

	logs, sub, err := _IERC20MigrationOutbox.contract.FilterLogs(opts, "CollateralMigrated", destinationRule)
	if err != nil {
		return nil, err
	}
	return &IERC20MigrationOutboxCollateralMigratedIterator{contract: _IERC20MigrationOutbox.contract, event: "CollateralMigrated", logs: logs, sub: sub}, nil
}

// WatchCollateralMigrated is a free log subscription operation binding the contract event 0x1368d2e52803cc941bb2f4a966f4040f00dd7d6483d7a924da121f7df2b20b26.
//
// Solidity: event CollateralMigrated(address indexed destination, uint256 amount)
func (_IERC20MigrationOutbox *IERC20MigrationOutboxFilterer) WatchCollateralMigrated(opts *bind.WatchOpts, sink chan<- *IERC20MigrationOutboxCollateralMigrated, destination []common.Address) (event.Subscription, error) {

	var destinationRule []interface{}
	for _, destinationItem := range destination {
		destinationRule = append(destinationRule, destinationItem)
	}

	logs, sub, err := _IERC20MigrationOutbox.contract.WatchLogs(opts, "CollateralMigrated", destinationRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(IERC20MigrationOutboxCollateralMigrated)
				if err := _IERC20MigrationOutbox.contract.UnpackLog(event, "CollateralMigrated", log); err != nil {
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

// ParseCollateralMigrated is a log parse operation binding the contract event 0x1368d2e52803cc941bb2f4a966f4040f00dd7d6483d7a924da121f7df2b20b26.
//
// Solidity: event CollateralMigrated(address indexed destination, uint256 amount)
func (_IERC20MigrationOutbox *IERC20MigrationOutboxFilterer) ParseCollateralMigrated(log types.Log) (*IERC20MigrationOutboxCollateralMigrated, error) {
	event := new(IERC20MigrationOutboxCollateralMigrated)
	if err := _IERC20MigrationOutbox.contract.UnpackLog(event, "CollateralMigrated", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
