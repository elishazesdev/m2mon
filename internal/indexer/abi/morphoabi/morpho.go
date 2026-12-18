// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package morphoabi

import (
	"context"
	"errors"
	"math/big"
	"strings"
	"time"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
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

// Authorization is an auto generated low-level Go binding around an user-defined struct.
type Authorization struct {
	Authorizer   common.Address
	Authorized   common.Address
	IsAuthorized bool
	Nonce        *big.Int
	Deadline     *big.Int
}

// MarketParams is an auto generated low-level Go binding around an user-defined struct.
type MarketParams struct {
	LoanToken       common.Address
	CollateralToken common.Address
	Oracle          common.Address
	Irm             common.Address
	Lltv            *big.Int
}

// Signature is an auto generated low-level Go binding around an user-defined struct.
type Signature struct {
	V uint8
	R [32]byte
	S [32]byte
}

// MorphoMetaData contains all meta data concerning the Morpho contract.
var MorphoMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[{\"name\":\"newOwner\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"DOMAIN_SEPARATOR\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"accrueInterest\",\"inputs\":[{\"name\":\"marketParams\",\"type\":\"tuple\",\"internalType\":\"structMarketParams\",\"components\":[{\"name\":\"loanToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"collateralToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"oracle\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"irm\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"lltv\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"borrow\",\"inputs\":[{\"name\":\"marketParams\",\"type\":\"tuple\",\"internalType\":\"structMarketParams\",\"components\":[{\"name\":\"loanToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"collateralToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"oracle\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"irm\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"lltv\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"name\":\"assets\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"shares\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"onBehalf\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"receiver\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"createMarket\",\"inputs\":[{\"name\":\"marketParams\",\"type\":\"tuple\",\"internalType\":\"structMarketParams\",\"components\":[{\"name\":\"loanToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"collateralToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"oracle\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"irm\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"lltv\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"enableIrm\",\"inputs\":[{\"name\":\"irm\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"enableLltv\",\"inputs\":[{\"name\":\"lltv\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"extSloads\",\"inputs\":[{\"name\":\"slots\",\"type\":\"bytes32[]\",\"internalType\":\"bytes32[]\"}],\"outputs\":[{\"name\":\"res\",\"type\":\"bytes32[]\",\"internalType\":\"bytes32[]\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"feeRecipient\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"flashLoan\",\"inputs\":[{\"name\":\"token\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"assets\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"data\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"idToMarketParams\",\"inputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"Id\"}],\"outputs\":[{\"name\":\"loanToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"collateralToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"oracle\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"irm\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"lltv\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"isAuthorized\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"isIrmEnabled\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"isLltvEnabled\",\"inputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"liquidate\",\"inputs\":[{\"name\":\"marketParams\",\"type\":\"tuple\",\"internalType\":\"structMarketParams\",\"components\":[{\"name\":\"loanToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"collateralToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"oracle\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"irm\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"lltv\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"name\":\"borrower\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"seizedAssets\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"repaidShares\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"data\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"market\",\"inputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"Id\"}],\"outputs\":[{\"name\":\"totalSupplyAssets\",\"type\":\"uint128\",\"internalType\":\"uint128\"},{\"name\":\"totalSupplyShares\",\"type\":\"uint128\",\"internalType\":\"uint128\"},{\"name\":\"totalBorrowAssets\",\"type\":\"uint128\",\"internalType\":\"uint128\"},{\"name\":\"totalBorrowShares\",\"type\":\"uint128\",\"internalType\":\"uint128\"},{\"name\":\"lastUpdate\",\"type\":\"uint128\",\"internalType\":\"uint128\"},{\"name\":\"fee\",\"type\":\"uint128\",\"internalType\":\"uint128\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"nonce\",\"inputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"owner\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"position\",\"inputs\":[{\"name\":\"\",\"type\":\"bytes32\",\"internalType\":\"Id\"},{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"supplyShares\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"borrowShares\",\"type\":\"uint128\",\"internalType\":\"uint128\"},{\"name\":\"collateral\",\"type\":\"uint128\",\"internalType\":\"uint128\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"repay\",\"inputs\":[{\"name\":\"marketParams\",\"type\":\"tuple\",\"internalType\":\"structMarketParams\",\"components\":[{\"name\":\"loanToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"collateralToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"oracle\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"irm\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"lltv\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"name\":\"assets\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"shares\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"onBehalf\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"data\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setAuthorization\",\"inputs\":[{\"name\":\"authorized\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"newIsAuthorized\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setAuthorizationWithSig\",\"inputs\":[{\"name\":\"authorization\",\"type\":\"tuple\",\"internalType\":\"structAuthorization\",\"components\":[{\"name\":\"authorizer\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"authorized\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"isAuthorized\",\"type\":\"bool\",\"internalType\":\"bool\"},{\"name\":\"nonce\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"deadline\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"name\":\"signature\",\"type\":\"tuple\",\"internalType\":\"structSignature\",\"components\":[{\"name\":\"v\",\"type\":\"uint8\",\"internalType\":\"uint8\"},{\"name\":\"r\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"s\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"}]}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setFee\",\"inputs\":[{\"name\":\"marketParams\",\"type\":\"tuple\",\"internalType\":\"structMarketParams\",\"components\":[{\"name\":\"loanToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"collateralToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"oracle\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"irm\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"lltv\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"name\":\"newFee\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setFeeRecipient\",\"inputs\":[{\"name\":\"newFeeRecipient\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"setOwner\",\"inputs\":[{\"name\":\"newOwner\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"supply\",\"inputs\":[{\"name\":\"marketParams\",\"type\":\"tuple\",\"internalType\":\"structMarketParams\",\"components\":[{\"name\":\"loanToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"collateralToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"oracle\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"irm\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"lltv\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"name\":\"assets\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"shares\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"onBehalf\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"data\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"supplyCollateral\",\"inputs\":[{\"name\":\"marketParams\",\"type\":\"tuple\",\"internalType\":\"structMarketParams\",\"components\":[{\"name\":\"loanToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"collateralToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"oracle\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"irm\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"lltv\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"name\":\"assets\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"onBehalf\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"data\",\"type\":\"bytes\",\"internalType\":\"bytes\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"withdraw\",\"inputs\":[{\"name\":\"marketParams\",\"type\":\"tuple\",\"internalType\":\"structMarketParams\",\"components\":[{\"name\":\"loanToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"collateralToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"oracle\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"irm\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"lltv\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"name\":\"assets\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"shares\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"onBehalf\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"receiver\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"withdrawCollateral\",\"inputs\":[{\"name\":\"marketParams\",\"type\":\"tuple\",\"internalType\":\"structMarketParams\",\"components\":[{\"name\":\"loanToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"collateralToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"oracle\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"irm\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"lltv\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]},{\"name\":\"assets\",\"type\":\"uint256\",\"internalType\":\"uint256\"},{\"name\":\"onBehalf\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"receiver\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"AccrueInterest\",\"inputs\":[{\"name\":\"id\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"Id\"},{\"name\":\"prevBorrowRate\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"interest\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"feeShares\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Borrow\",\"inputs\":[{\"name\":\"id\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"Id\"},{\"name\":\"caller\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"onBehalf\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"receiver\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"assets\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"shares\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"CreateMarket\",\"inputs\":[{\"name\":\"id\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"Id\"},{\"name\":\"marketParams\",\"type\":\"tuple\",\"indexed\":false,\"internalType\":\"structMarketParams\",\"components\":[{\"name\":\"loanToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"collateralToken\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"oracle\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"irm\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"lltv\",\"type\":\"uint256\",\"internalType\":\"uint256\"}]}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"EnableIrm\",\"inputs\":[{\"name\":\"irm\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"EnableLltv\",\"inputs\":[{\"name\":\"lltv\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"FlashLoan\",\"inputs\":[{\"name\":\"caller\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"token\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"assets\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"IncrementNonce\",\"inputs\":[{\"name\":\"caller\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"authorizer\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"usedNonce\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Liquidate\",\"inputs\":[{\"name\":\"id\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"Id\"},{\"name\":\"caller\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"borrower\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"repaidAssets\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"repaidShares\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"seizedAssets\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"badDebtAssets\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"badDebtShares\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Repay\",\"inputs\":[{\"name\":\"id\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"Id\"},{\"name\":\"caller\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"onBehalf\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"assets\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"shares\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SetAuthorization\",\"inputs\":[{\"name\":\"caller\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"authorizer\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"authorized\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"newIsAuthorized\",\"type\":\"bool\",\"indexed\":false,\"internalType\":\"bool\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SetFee\",\"inputs\":[{\"name\":\"id\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"Id\"},{\"name\":\"newFee\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SetFeeRecipient\",\"inputs\":[{\"name\":\"newFeeRecipient\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SetOwner\",\"inputs\":[{\"name\":\"newOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Supply\",\"inputs\":[{\"name\":\"id\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"Id\"},{\"name\":\"caller\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"onBehalf\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"assets\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"shares\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"SupplyCollateral\",\"inputs\":[{\"name\":\"id\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"Id\"},{\"name\":\"caller\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"onBehalf\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"assets\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Withdraw\",\"inputs\":[{\"name\":\"id\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"Id\"},{\"name\":\"caller\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"onBehalf\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"receiver\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"assets\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"shares\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"WithdrawCollateral\",\"inputs\":[{\"name\":\"id\",\"type\":\"bytes32\",\"indexed\":true,\"internalType\":\"Id\"},{\"name\":\"caller\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"onBehalf\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"receiver\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"assets\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"}],\"anonymous\":false}]",
}

// MorphoABI is the input ABI used to generate the binding from.
// Deprecated: Use MorphoMetaData.ABI instead.
var MorphoABI = MorphoMetaData.ABI

// Morpho is an auto generated Go binding around an Ethereum contract.
type Morpho struct {
	MorphoCaller     // Read-only binding to the contract
	MorphoTransactor // Write-only binding to the contract
	MorphoFilterer   // Log filterer for contract events
}

// MorphoCaller is an auto generated read-only Go binding around an Ethereum contract.
type MorphoCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MorphoTransactor is an auto generated write-only Go binding around an Ethereum contract.
type MorphoTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MorphoFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type MorphoFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// MorphoSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type MorphoSession struct {
	Contract     *Morpho           // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// MorphoCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type MorphoCallerSession struct {
	Contract *MorphoCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts // Call options to use throughout this session
}

// MorphoTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type MorphoTransactorSession struct {
	Contract     *MorphoTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// MorphoRaw is an auto generated low-level Go binding around an Ethereum contract.
type MorphoRaw struct {
	Contract *Morpho // Generic contract binding to access the raw methods on
}

// MorphoCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type MorphoCallerRaw struct {
	Contract *MorphoCaller // Generic read-only contract binding to access the raw methods on
}

// MorphoTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type MorphoTransactorRaw struct {
	Contract *MorphoTransactor // Generic write-only contract binding to access the raw methods on
}

// NewMorpho creates a new instance of Morpho, bound to a specific deployed contract.
func NewMorpho(address common.Address, backend bind.ContractBackend) (*Morpho, error) {
	contract, err := bindMorpho(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &Morpho{MorphoCaller: MorphoCaller{contract: contract}, MorphoTransactor: MorphoTransactor{contract: contract}, MorphoFilterer: MorphoFilterer{contract: contract}}, nil
}

// NewMorphoCaller creates a new read-only instance of Morpho, bound to a specific deployed contract.
func NewMorphoCaller(address common.Address, caller bind.ContractCaller) (*MorphoCaller, error) {
	contract, err := bindMorpho(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &MorphoCaller{contract: contract}, nil
}

// NewMorphoTransactor creates a new write-only instance of Morpho, bound to a specific deployed contract.
func NewMorphoTransactor(address common.Address, transactor bind.ContractTransactor) (*MorphoTransactor, error) {
	contract, err := bindMorpho(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &MorphoTransactor{contract: contract}, nil
}

// NewMorphoFilterer creates a new log filterer instance of Morpho, bound to a specific deployed contract.
func NewMorphoFilterer(address common.Address, filterer bind.ContractFilterer) (*MorphoFilterer, error) {
	contract, err := bindMorpho(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &MorphoFilterer{contract: contract}, nil
}

// bindMorpho binds a generic wrapper to an already deployed contract.
func bindMorpho(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := MorphoMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Morpho *MorphoRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Morpho.Contract.MorphoCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Morpho *MorphoRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Morpho.Contract.MorphoTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Morpho *MorphoRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Morpho.Contract.MorphoTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_Morpho *MorphoCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _Morpho.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_Morpho *MorphoTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _Morpho.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_Morpho *MorphoTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _Morpho.Contract.contract.Transact(opts, method, params...)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_Morpho *MorphoCaller) DOMAINSEPARATOR(opts *bind.CallOpts) ([32]byte, error) {
	var out []interface{}
	err := _Morpho.contract.Call(opts, &out, "DOMAIN_SEPARATOR")

	if err != nil {
		return *new([32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([32]byte)).(*[32]byte)

	return out0, err

}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_Morpho *MorphoSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _Morpho.Contract.DOMAINSEPARATOR(&_Morpho.CallOpts)
}

// DOMAINSEPARATOR is a free data retrieval call binding the contract method 0x3644e515.
//
// Solidity: function DOMAIN_SEPARATOR() view returns(bytes32)
func (_Morpho *MorphoCallerSession) DOMAINSEPARATOR() ([32]byte, error) {
	return _Morpho.Contract.DOMAINSEPARATOR(&_Morpho.CallOpts)
}

// ExtSloads is a free data retrieval call binding the contract method 0x7784c685.
//
// Solidity: function extSloads(bytes32[] slots) view returns(bytes32[] res)
func (_Morpho *MorphoCaller) ExtSloads(opts *bind.CallOpts, slots [][32]byte) ([][32]byte, error) {
	var out []interface{}
	err := _Morpho.contract.Call(opts, &out, "extSloads", slots)

	if err != nil {
		return *new([][32]byte), err
	}

	out0 := *abi.ConvertType(out[0], new([][32]byte)).(*[][32]byte)

	return out0, err

}

// ExtSloads is a free data retrieval call binding the contract method 0x7784c685.
//
// Solidity: function extSloads(bytes32[] slots) view returns(bytes32[] res)
func (_Morpho *MorphoSession) ExtSloads(slots [][32]byte) ([][32]byte, error) {
	return _Morpho.Contract.ExtSloads(&_Morpho.CallOpts, slots)
}

// ExtSloads is a free data retrieval call binding the contract method 0x7784c685.
//
// Solidity: function extSloads(bytes32[] slots) view returns(bytes32[] res)
func (_Morpho *MorphoCallerSession) ExtSloads(slots [][32]byte) ([][32]byte, error) {
	return _Morpho.Contract.ExtSloads(&_Morpho.CallOpts, slots)
}

// FeeRecipient is a free data retrieval call binding the contract method 0x46904840.
//
// Solidity: function feeRecipient() view returns(address)
func (_Morpho *MorphoCaller) FeeRecipient(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Morpho.contract.Call(opts, &out, "feeRecipient")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// FeeRecipient is a free data retrieval call binding the contract method 0x46904840.
//
// Solidity: function feeRecipient() view returns(address)
func (_Morpho *MorphoSession) FeeRecipient() (common.Address, error) {
	return _Morpho.Contract.FeeRecipient(&_Morpho.CallOpts)
}

// FeeRecipient is a free data retrieval call binding the contract method 0x46904840.
//
// Solidity: function feeRecipient() view returns(address)
func (_Morpho *MorphoCallerSession) FeeRecipient() (common.Address, error) {
	return _Morpho.Contract.FeeRecipient(&_Morpho.CallOpts)
}

// IdToMarketParams is a free data retrieval call binding the contract method 0x2c3c9157.
//
// Solidity: function idToMarketParams(bytes32 ) view returns(address loanToken, address collateralToken, address oracle, address irm, uint256 lltv)
func (_Morpho *MorphoCaller) IdToMarketParams(opts *bind.CallOpts, arg0 [32]byte) (struct {
	LoanToken       common.Address
	CollateralToken common.Address
	Oracle          common.Address
	Irm             common.Address
	Lltv            *big.Int
}, error) {
	var out []interface{}
	err := _Morpho.contract.Call(opts, &out, "idToMarketParams", arg0)

	outstruct := new(struct {
		LoanToken       common.Address
		CollateralToken common.Address
		Oracle          common.Address
		Irm             common.Address
		Lltv            *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.LoanToken = *abi.ConvertType(out[0], new(common.Address)).(*common.Address)
	outstruct.CollateralToken = *abi.ConvertType(out[1], new(common.Address)).(*common.Address)
	outstruct.Oracle = *abi.ConvertType(out[2], new(common.Address)).(*common.Address)
	outstruct.Irm = *abi.ConvertType(out[3], new(common.Address)).(*common.Address)
	outstruct.Lltv = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// IdToMarketParams is a free data retrieval call binding the contract method 0x2c3c9157.
//
// Solidity: function idToMarketParams(bytes32 ) view returns(address loanToken, address collateralToken, address oracle, address irm, uint256 lltv)
func (_Morpho *MorphoSession) IdToMarketParams(arg0 [32]byte) (struct {
	LoanToken       common.Address
	CollateralToken common.Address
	Oracle          common.Address
	Irm             common.Address
	Lltv            *big.Int
}, error) {
	return _Morpho.Contract.IdToMarketParams(&_Morpho.CallOpts, arg0)
}

// IdToMarketParams is a free data retrieval call binding the contract method 0x2c3c9157.
//
// Solidity: function idToMarketParams(bytes32 ) view returns(address loanToken, address collateralToken, address oracle, address irm, uint256 lltv)
func (_Morpho *MorphoCallerSession) IdToMarketParams(arg0 [32]byte) (struct {
	LoanToken       common.Address
	CollateralToken common.Address
	Oracle          common.Address
	Irm             common.Address
	Lltv            *big.Int
}, error) {
	return _Morpho.Contract.IdToMarketParams(&_Morpho.CallOpts, arg0)
}

// IsAuthorized is a free data retrieval call binding the contract method 0x65e4ad9e.
//
// Solidity: function isAuthorized(address , address ) view returns(bool)
func (_Morpho *MorphoCaller) IsAuthorized(opts *bind.CallOpts, arg0 common.Address, arg1 common.Address) (bool, error) {
	var out []interface{}
	err := _Morpho.contract.Call(opts, &out, "isAuthorized", arg0, arg1)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsAuthorized is a free data retrieval call binding the contract method 0x65e4ad9e.
//
// Solidity: function isAuthorized(address , address ) view returns(bool)
func (_Morpho *MorphoSession) IsAuthorized(arg0 common.Address, arg1 common.Address) (bool, error) {
	return _Morpho.Contract.IsAuthorized(&_Morpho.CallOpts, arg0, arg1)
}

// IsAuthorized is a free data retrieval call binding the contract method 0x65e4ad9e.
//
// Solidity: function isAuthorized(address , address ) view returns(bool)
func (_Morpho *MorphoCallerSession) IsAuthorized(arg0 common.Address, arg1 common.Address) (bool, error) {
	return _Morpho.Contract.IsAuthorized(&_Morpho.CallOpts, arg0, arg1)
}

// IsIrmEnabled is a free data retrieval call binding the contract method 0xf2b863ce.
//
// Solidity: function isIrmEnabled(address ) view returns(bool)
func (_Morpho *MorphoCaller) IsIrmEnabled(opts *bind.CallOpts, arg0 common.Address) (bool, error) {
	var out []interface{}
	err := _Morpho.contract.Call(opts, &out, "isIrmEnabled", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsIrmEnabled is a free data retrieval call binding the contract method 0xf2b863ce.
//
// Solidity: function isIrmEnabled(address ) view returns(bool)
func (_Morpho *MorphoSession) IsIrmEnabled(arg0 common.Address) (bool, error) {
	return _Morpho.Contract.IsIrmEnabled(&_Morpho.CallOpts, arg0)
}

// IsIrmEnabled is a free data retrieval call binding the contract method 0xf2b863ce.
//
// Solidity: function isIrmEnabled(address ) view returns(bool)
func (_Morpho *MorphoCallerSession) IsIrmEnabled(arg0 common.Address) (bool, error) {
	return _Morpho.Contract.IsIrmEnabled(&_Morpho.CallOpts, arg0)
}

// IsLltvEnabled is a free data retrieval call binding the contract method 0xb485f3b8.
//
// Solidity: function isLltvEnabled(uint256 ) view returns(bool)
func (_Morpho *MorphoCaller) IsLltvEnabled(opts *bind.CallOpts, arg0 *big.Int) (bool, error) {
	var out []interface{}
	err := _Morpho.contract.Call(opts, &out, "isLltvEnabled", arg0)

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// IsLltvEnabled is a free data retrieval call binding the contract method 0xb485f3b8.
//
// Solidity: function isLltvEnabled(uint256 ) view returns(bool)
func (_Morpho *MorphoSession) IsLltvEnabled(arg0 *big.Int) (bool, error) {
	return _Morpho.Contract.IsLltvEnabled(&_Morpho.CallOpts, arg0)
}

// IsLltvEnabled is a free data retrieval call binding the contract method 0xb485f3b8.
//
// Solidity: function isLltvEnabled(uint256 ) view returns(bool)
func (_Morpho *MorphoCallerSession) IsLltvEnabled(arg0 *big.Int) (bool, error) {
	return _Morpho.Contract.IsLltvEnabled(&_Morpho.CallOpts, arg0)
}

// Market is a free data retrieval call binding the contract method 0x5c60e39a.
//
// Solidity: function market(bytes32 ) view returns(uint128 totalSupplyAssets, uint128 totalSupplyShares, uint128 totalBorrowAssets, uint128 totalBorrowShares, uint128 lastUpdate, uint128 fee)
func (_Morpho *MorphoCaller) Market(opts *bind.CallOpts, arg0 [32]byte) (struct {
	TotalSupplyAssets *big.Int
	TotalSupplyShares *big.Int
	TotalBorrowAssets *big.Int
	TotalBorrowShares *big.Int
	LastUpdate        *big.Int
	Fee               *big.Int
}, error) {
	var out []interface{}
	err := _Morpho.contract.Call(opts, &out, "market", arg0)

	outstruct := new(struct {
		TotalSupplyAssets *big.Int
		TotalSupplyShares *big.Int
		TotalBorrowAssets *big.Int
		TotalBorrowShares *big.Int
		LastUpdate        *big.Int
		Fee               *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.TotalSupplyAssets = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.TotalSupplyShares = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.TotalBorrowAssets = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)
	outstruct.TotalBorrowShares = *abi.ConvertType(out[3], new(*big.Int)).(**big.Int)
	outstruct.LastUpdate = *abi.ConvertType(out[4], new(*big.Int)).(**big.Int)
	outstruct.Fee = *abi.ConvertType(out[5], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// Market is a free data retrieval call binding the contract method 0x5c60e39a.
//
// Solidity: function market(bytes32 ) view returns(uint128 totalSupplyAssets, uint128 totalSupplyShares, uint128 totalBorrowAssets, uint128 totalBorrowShares, uint128 lastUpdate, uint128 fee)
func (_Morpho *MorphoSession) Market(arg0 [32]byte) (struct {
	TotalSupplyAssets *big.Int
	TotalSupplyShares *big.Int
	TotalBorrowAssets *big.Int
	TotalBorrowShares *big.Int
	LastUpdate        *big.Int
	Fee               *big.Int
}, error) {
	return _Morpho.Contract.Market(&_Morpho.CallOpts, arg0)
}

// Market is a free data retrieval call binding the contract method 0x5c60e39a.
//
// Solidity: function market(bytes32 ) view returns(uint128 totalSupplyAssets, uint128 totalSupplyShares, uint128 totalBorrowAssets, uint128 totalBorrowShares, uint128 lastUpdate, uint128 fee)
func (_Morpho *MorphoCallerSession) Market(arg0 [32]byte) (struct {
	TotalSupplyAssets *big.Int
	TotalSupplyShares *big.Int
	TotalBorrowAssets *big.Int
	TotalBorrowShares *big.Int
	LastUpdate        *big.Int
	Fee               *big.Int
}, error) {
	return _Morpho.Contract.Market(&_Morpho.CallOpts, arg0)
}

// Nonce is a free data retrieval call binding the contract method 0x70ae92d2.
//
// Solidity: function nonce(address ) view returns(uint256)
func (_Morpho *MorphoCaller) Nonce(opts *bind.CallOpts, arg0 common.Address) (*big.Int, error) {
	var out []interface{}
	err := _Morpho.contract.Call(opts, &out, "nonce", arg0)

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// Nonce is a free data retrieval call binding the contract method 0x70ae92d2.
//
// Solidity: function nonce(address ) view returns(uint256)
func (_Morpho *MorphoSession) Nonce(arg0 common.Address) (*big.Int, error) {
	return _Morpho.Contract.Nonce(&_Morpho.CallOpts, arg0)
}

// Nonce is a free data retrieval call binding the contract method 0x70ae92d2.
//
// Solidity: function nonce(address ) view returns(uint256)
func (_Morpho *MorphoCallerSession) Nonce(arg0 common.Address) (*big.Int, error) {
	return _Morpho.Contract.Nonce(&_Morpho.CallOpts, arg0)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Morpho *MorphoCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _Morpho.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Morpho *MorphoSession) Owner() (common.Address, error) {
	return _Morpho.Contract.Owner(&_Morpho.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_Morpho *MorphoCallerSession) Owner() (common.Address, error) {
	return _Morpho.Contract.Owner(&_Morpho.CallOpts)
}

// Position is a free data retrieval call binding the contract method 0x93c52062.
//
// Solidity: function position(bytes32 , address ) view returns(uint256 supplyShares, uint128 borrowShares, uint128 collateral)
func (_Morpho *MorphoCaller) Position(opts *bind.CallOpts, arg0 [32]byte, arg1 common.Address) (struct {
	SupplyShares *big.Int
	BorrowShares *big.Int
	Collateral   *big.Int
}, error) {
	var out []interface{}
	err := _Morpho.contract.Call(opts, &out, "position", arg0, arg1)

	outstruct := new(struct {
		SupplyShares *big.Int
		BorrowShares *big.Int
		Collateral   *big.Int
	})
	if err != nil {
		return *outstruct, err
	}

	outstruct.SupplyShares = *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)
	outstruct.BorrowShares = *abi.ConvertType(out[1], new(*big.Int)).(**big.Int)
	outstruct.Collateral = *abi.ConvertType(out[2], new(*big.Int)).(**big.Int)

	return *outstruct, err

}

// Position is a free data retrieval call binding the contract method 0x93c52062.
//
// Solidity: function position(bytes32 , address ) view returns(uint256 supplyShares, uint128 borrowShares, uint128 collateral)
func (_Morpho *MorphoSession) Position(arg0 [32]byte, arg1 common.Address) (struct {
	SupplyShares *big.Int
	BorrowShares *big.Int
	Collateral   *big.Int
}, error) {
	return _Morpho.Contract.Position(&_Morpho.CallOpts, arg0, arg1)
}

// Position is a free data retrieval call binding the contract method 0x93c52062.
//
// Solidity: function position(bytes32 , address ) view returns(uint256 supplyShares, uint128 borrowShares, uint128 collateral)
func (_Morpho *MorphoCallerSession) Position(arg0 [32]byte, arg1 common.Address) (struct {
	SupplyShares *big.Int
	BorrowShares *big.Int
	Collateral   *big.Int
}, error) {
	return _Morpho.Contract.Position(&_Morpho.CallOpts, arg0, arg1)
}

// AccrueInterest is a paid mutator transaction binding the contract method 0x151c1ade.
//
// Solidity: function accrueInterest((address,address,address,address,uint256) marketParams) returns()
func (_Morpho *MorphoTransactor) AccrueInterest(opts *bind.TransactOpts, marketParams MarketParams) (*types.Transaction, error) {
	return _Morpho.contract.Transact(opts, "accrueInterest", marketParams)
}

// AccrueInterest is a paid mutator transaction binding the contract method 0x151c1ade.
//
// Solidity: function accrueInterest((address,address,address,address,uint256) marketParams) returns()
func (_Morpho *MorphoSession) AccrueInterest(marketParams MarketParams) (*types.Transaction, error) {
	return _Morpho.Contract.AccrueInterest(&_Morpho.TransactOpts, marketParams)
}

// AccrueInterest is a paid mutator transaction binding the contract method 0x151c1ade.
//
// Solidity: function accrueInterest((address,address,address,address,uint256) marketParams) returns()
func (_Morpho *MorphoTransactorSession) AccrueInterest(marketParams MarketParams) (*types.Transaction, error) {
	return _Morpho.Contract.AccrueInterest(&_Morpho.TransactOpts, marketParams)
}

// Borrow is a paid mutator transaction binding the contract method 0x50d8cd4b.
//
// Solidity: function borrow((address,address,address,address,uint256) marketParams, uint256 assets, uint256 shares, address onBehalf, address receiver) returns(uint256, uint256)
func (_Morpho *MorphoTransactor) Borrow(opts *bind.TransactOpts, marketParams MarketParams, assets *big.Int, shares *big.Int, onBehalf common.Address, receiver common.Address) (*types.Transaction, error) {
	return _Morpho.contract.Transact(opts, "borrow", marketParams, assets, shares, onBehalf, receiver)
}

// Borrow is a paid mutator transaction binding the contract method 0x50d8cd4b.
//
// Solidity: function borrow((address,address,address,address,uint256) marketParams, uint256 assets, uint256 shares, address onBehalf, address receiver) returns(uint256, uint256)
func (_Morpho *MorphoSession) Borrow(marketParams MarketParams, assets *big.Int, shares *big.Int, onBehalf common.Address, receiver common.Address) (*types.Transaction, error) {
	return _Morpho.Contract.Borrow(&_Morpho.TransactOpts, marketParams, assets, shares, onBehalf, receiver)
}

// Borrow is a paid mutator transaction binding the contract method 0x50d8cd4b.
//
// Solidity: function borrow((address,address,address,address,uint256) marketParams, uint256 assets, uint256 shares, address onBehalf, address receiver) returns(uint256, uint256)
func (_Morpho *MorphoTransactorSession) Borrow(marketParams MarketParams, assets *big.Int, shares *big.Int, onBehalf common.Address, receiver common.Address) (*types.Transaction, error) {
	return _Morpho.Contract.Borrow(&_Morpho.TransactOpts, marketParams, assets, shares, onBehalf, receiver)
}

// CreateMarket is a paid mutator transaction binding the contract method 0x8c1358a2.
//
// Solidity: function createMarket((address,address,address,address,uint256) marketParams) returns()
func (_Morpho *MorphoTransactor) CreateMarket(opts *bind.TransactOpts, marketParams MarketParams) (*types.Transaction, error) {
	return _Morpho.contract.Transact(opts, "createMarket", marketParams)
}

// CreateMarket is a paid mutator transaction binding the contract method 0x8c1358a2.
//
// Solidity: function createMarket((address,address,address,address,uint256) marketParams) returns()
func (_Morpho *MorphoSession) CreateMarket(marketParams MarketParams) (*types.Transaction, error) {
	return _Morpho.Contract.CreateMarket(&_Morpho.TransactOpts, marketParams)
}

// CreateMarket is a paid mutator transaction binding the contract method 0x8c1358a2.
//
// Solidity: function createMarket((address,address,address,address,uint256) marketParams) returns()
func (_Morpho *MorphoTransactorSession) CreateMarket(marketParams MarketParams) (*types.Transaction, error) {
	return _Morpho.Contract.CreateMarket(&_Morpho.TransactOpts, marketParams)
}

// EnableIrm is a paid mutator transaction binding the contract method 0x5a64f51e.
//
// Solidity: function enableIrm(address irm) returns()
func (_Morpho *MorphoTransactor) EnableIrm(opts *bind.TransactOpts, irm common.Address) (*types.Transaction, error) {
	return _Morpho.contract.Transact(opts, "enableIrm", irm)
}

// EnableIrm is a paid mutator transaction binding the contract method 0x5a64f51e.
//
// Solidity: function enableIrm(address irm) returns()
func (_Morpho *MorphoSession) EnableIrm(irm common.Address) (*types.Transaction, error) {
	return _Morpho.Contract.EnableIrm(&_Morpho.TransactOpts, irm)
}

// EnableIrm is a paid mutator transaction binding the contract method 0x5a64f51e.
//
// Solidity: function enableIrm(address irm) returns()
func (_Morpho *MorphoTransactorSession) EnableIrm(irm common.Address) (*types.Transaction, error) {
	return _Morpho.Contract.EnableIrm(&_Morpho.TransactOpts, irm)
}

// EnableLltv is a paid mutator transaction binding the contract method 0x4d98a93b.
//
// Solidity: function enableLltv(uint256 lltv) returns()
func (_Morpho *MorphoTransactor) EnableLltv(opts *bind.TransactOpts, lltv *big.Int) (*types.Transaction, error) {
	return _Morpho.contract.Transact(opts, "enableLltv", lltv)
}

// EnableLltv is a paid mutator transaction binding the contract method 0x4d98a93b.
//
// Solidity: function enableLltv(uint256 lltv) returns()
func (_Morpho *MorphoSession) EnableLltv(lltv *big.Int) (*types.Transaction, error) {
	return _Morpho.Contract.EnableLltv(&_Morpho.TransactOpts, lltv)
}

// EnableLltv is a paid mutator transaction binding the contract method 0x4d98a93b.
//
// Solidity: function enableLltv(uint256 lltv) returns()
func (_Morpho *MorphoTransactorSession) EnableLltv(lltv *big.Int) (*types.Transaction, error) {
	return _Morpho.Contract.EnableLltv(&_Morpho.TransactOpts, lltv)
}

// FlashLoan is a paid mutator transaction binding the contract method 0xe0232b42.
//
// Solidity: function flashLoan(address token, uint256 assets, bytes data) returns()
func (_Morpho *MorphoTransactor) FlashLoan(opts *bind.TransactOpts, token common.Address, assets *big.Int, data []byte) (*types.Transaction, error) {
	return _Morpho.contract.Transact(opts, "flashLoan", token, assets, data)
}

// FlashLoan is a paid mutator transaction binding the contract method 0xe0232b42.
//
// Solidity: function flashLoan(address token, uint256 assets, bytes data) returns()
func (_Morpho *MorphoSession) FlashLoan(token common.Address, assets *big.Int, data []byte) (*types.Transaction, error) {
	return _Morpho.Contract.FlashLoan(&_Morpho.TransactOpts, token, assets, data)
}

// FlashLoan is a paid mutator transaction binding the contract method 0xe0232b42.
//
// Solidity: function flashLoan(address token, uint256 assets, bytes data) returns()
func (_Morpho *MorphoTransactorSession) FlashLoan(token common.Address, assets *big.Int, data []byte) (*types.Transaction, error) {
	return _Morpho.Contract.FlashLoan(&_Morpho.TransactOpts, token, assets, data)
}

// Liquidate is a paid mutator transaction binding the contract method 0xd8eabcb8.
//
// Solidity: function liquidate((address,address,address,address,uint256) marketParams, address borrower, uint256 seizedAssets, uint256 repaidShares, bytes data) returns(uint256, uint256)
func (_Morpho *MorphoTransactor) Liquidate(opts *bind.TransactOpts, marketParams MarketParams, borrower common.Address, seizedAssets *big.Int, repaidShares *big.Int, data []byte) (*types.Transaction, error) {
	return _Morpho.contract.Transact(opts, "liquidate", marketParams, borrower, seizedAssets, repaidShares, data)
}

// Liquidate is a paid mutator transaction binding the contract method 0xd8eabcb8.
//
// Solidity: function liquidate((address,address,address,address,uint256) marketParams, address borrower, uint256 seizedAssets, uint256 repaidShares, bytes data) returns(uint256, uint256)
func (_Morpho *MorphoSession) Liquidate(marketParams MarketParams, borrower common.Address, seizedAssets *big.Int, repaidShares *big.Int, data []byte) (*types.Transaction, error) {
	return _Morpho.Contract.Liquidate(&_Morpho.TransactOpts, marketParams, borrower, seizedAssets, repaidShares, data)
}

// Liquidate is a paid mutator transaction binding the contract method 0xd8eabcb8.
//
// Solidity: function liquidate((address,address,address,address,uint256) marketParams, address borrower, uint256 seizedAssets, uint256 repaidShares, bytes data) returns(uint256, uint256)
func (_Morpho *MorphoTransactorSession) Liquidate(marketParams MarketParams, borrower common.Address, seizedAssets *big.Int, repaidShares *big.Int, data []byte) (*types.Transaction, error) {
	return _Morpho.Contract.Liquidate(&_Morpho.TransactOpts, marketParams, borrower, seizedAssets, repaidShares, data)
}

// Repay is a paid mutator transaction binding the contract method 0x20b76e81.
//
// Solidity: function repay((address,address,address,address,uint256) marketParams, uint256 assets, uint256 shares, address onBehalf, bytes data) returns(uint256, uint256)
func (_Morpho *MorphoTransactor) Repay(opts *bind.TransactOpts, marketParams MarketParams, assets *big.Int, shares *big.Int, onBehalf common.Address, data []byte) (*types.Transaction, error) {
	return _Morpho.contract.Transact(opts, "repay", marketParams, assets, shares, onBehalf, data)
}

// Repay is a paid mutator transaction binding the contract method 0x20b76e81.
//
// Solidity: function repay((address,address,address,address,uint256) marketParams, uint256 assets, uint256 shares, address onBehalf, bytes data) returns(uint256, uint256)
func (_Morpho *MorphoSession) Repay(marketParams MarketParams, assets *big.Int, shares *big.Int, onBehalf common.Address, data []byte) (*types.Transaction, error) {
	return _Morpho.Contract.Repay(&_Morpho.TransactOpts, marketParams, assets, shares, onBehalf, data)
}

// Repay is a paid mutator transaction binding the contract method 0x20b76e81.
//
// Solidity: function repay((address,address,address,address,uint256) marketParams, uint256 assets, uint256 shares, address onBehalf, bytes data) returns(uint256, uint256)
func (_Morpho *MorphoTransactorSession) Repay(marketParams MarketParams, assets *big.Int, shares *big.Int, onBehalf common.Address, data []byte) (*types.Transaction, error) {
	return _Morpho.Contract.Repay(&_Morpho.TransactOpts, marketParams, assets, shares, onBehalf, data)
}

// SetAuthorization is a paid mutator transaction binding the contract method 0xeecea000.
//
// Solidity: function setAuthorization(address authorized, bool newIsAuthorized) returns()
func (_Morpho *MorphoTransactor) SetAuthorization(opts *bind.TransactOpts, authorized common.Address, newIsAuthorized bool) (*types.Transaction, error) {
	return _Morpho.contract.Transact(opts, "setAuthorization", authorized, newIsAuthorized)
}

// SetAuthorization is a paid mutator transaction binding the contract method 0xeecea000.
//
// Solidity: function setAuthorization(address authorized, bool newIsAuthorized) returns()
func (_Morpho *MorphoSession) SetAuthorization(authorized common.Address, newIsAuthorized bool) (*types.Transaction, error) {
	return _Morpho.Contract.SetAuthorization(&_Morpho.TransactOpts, authorized, newIsAuthorized)
}

// SetAuthorization is a paid mutator transaction binding the contract method 0xeecea000.
//
// Solidity: function setAuthorization(address authorized, bool newIsAuthorized) returns()
func (_Morpho *MorphoTransactorSession) SetAuthorization(authorized common.Address, newIsAuthorized bool) (*types.Transaction, error) {
	return _Morpho.Contract.SetAuthorization(&_Morpho.TransactOpts, authorized, newIsAuthorized)
}

// SetAuthorizationWithSig is a paid mutator transaction binding the contract method 0x8069218f.
//
// Solidity: function setAuthorizationWithSig((address,address,bool,uint256,uint256) authorization, (uint8,bytes32,bytes32) signature) returns()
func (_Morpho *MorphoTransactor) SetAuthorizationWithSig(opts *bind.TransactOpts, authorization Authorization, signature Signature) (*types.Transaction, error) {
	return _Morpho.contract.Transact(opts, "setAuthorizationWithSig", authorization, signature)
}

// SetAuthorizationWithSig is a paid mutator transaction binding the contract method 0x8069218f.
//
// Solidity: function setAuthorizationWithSig((address,address,bool,uint256,uint256) authorization, (uint8,bytes32,bytes32) signature) returns()
func (_Morpho *MorphoSession) SetAuthorizationWithSig(authorization Authorization, signature Signature) (*types.Transaction, error) {
	return _Morpho.Contract.SetAuthorizationWithSig(&_Morpho.TransactOpts, authorization, signature)
}

// SetAuthorizationWithSig is a paid mutator transaction binding the contract method 0x8069218f.
//
// Solidity: function setAuthorizationWithSig((address,address,bool,uint256,uint256) authorization, (uint8,bytes32,bytes32) signature) returns()
func (_Morpho *MorphoTransactorSession) SetAuthorizationWithSig(authorization Authorization, signature Signature) (*types.Transaction, error) {
	return _Morpho.Contract.SetAuthorizationWithSig(&_Morpho.TransactOpts, authorization, signature)
}

// SetFee is a paid mutator transaction binding the contract method 0x2b4f013c.
//
// Solidity: function setFee((address,address,address,address,uint256) marketParams, uint256 newFee) returns()
func (_Morpho *MorphoTransactor) SetFee(opts *bind.TransactOpts, marketParams MarketParams, newFee *big.Int) (*types.Transaction, error) {
	return _Morpho.contract.Transact(opts, "setFee", marketParams, newFee)
}

// SetFee is a paid mutator transaction binding the contract method 0x2b4f013c.
//
// Solidity: function setFee((address,address,address,address,uint256) marketParams, uint256 newFee) returns()
func (_Morpho *MorphoSession) SetFee(marketParams MarketParams, newFee *big.Int) (*types.Transaction, error) {
	return _Morpho.Contract.SetFee(&_Morpho.TransactOpts, marketParams, newFee)
}

// SetFee is a paid mutator transaction binding the contract method 0x2b4f013c.
//
// Solidity: function setFee((address,address,address,address,uint256) marketParams, uint256 newFee) returns()
func (_Morpho *MorphoTransactorSession) SetFee(marketParams MarketParams, newFee *big.Int) (*types.Transaction, error) {
	return _Morpho.Contract.SetFee(&_Morpho.TransactOpts, marketParams, newFee)
}

// SetFeeRecipient is a paid mutator transaction binding the contract method 0xe74b981b.
//
// Solidity: function setFeeRecipient(address newFeeRecipient) returns()
func (_Morpho *MorphoTransactor) SetFeeRecipient(opts *bind.TransactOpts, newFeeRecipient common.Address) (*types.Transaction, error) {
	return _Morpho.contract.Transact(opts, "setFeeRecipient", newFeeRecipient)
}

// SetFeeRecipient is a paid mutator transaction binding the contract method 0xe74b981b.
//
// Solidity: function setFeeRecipient(address newFeeRecipient) returns()
func (_Morpho *MorphoSession) SetFeeRecipient(newFeeRecipient common.Address) (*types.Transaction, error) {
	return _Morpho.Contract.SetFeeRecipient(&_Morpho.TransactOpts, newFeeRecipient)
}

// SetFeeRecipient is a paid mutator transaction binding the contract method 0xe74b981b.
//
// Solidity: function setFeeRecipient(address newFeeRecipient) returns()
func (_Morpho *MorphoTransactorSession) SetFeeRecipient(newFeeRecipient common.Address) (*types.Transaction, error) {
	return _Morpho.Contract.SetFeeRecipient(&_Morpho.TransactOpts, newFeeRecipient)
}

// SetOwner is a paid mutator transaction binding the contract method 0x13af4035.
//
// Solidity: function setOwner(address newOwner) returns()
func (_Morpho *MorphoTransactor) SetOwner(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _Morpho.contract.Transact(opts, "setOwner", newOwner)
}

// SetOwner is a paid mutator transaction binding the contract method 0x13af4035.
//
// Solidity: function setOwner(address newOwner) returns()
func (_Morpho *MorphoSession) SetOwner(newOwner common.Address) (*types.Transaction, error) {
	return _Morpho.Contract.SetOwner(&_Morpho.TransactOpts, newOwner)
}

// SetOwner is a paid mutator transaction binding the contract method 0x13af4035.
//
// Solidity: function setOwner(address newOwner) returns()
func (_Morpho *MorphoTransactorSession) SetOwner(newOwner common.Address) (*types.Transaction, error) {
	return _Morpho.Contract.SetOwner(&_Morpho.TransactOpts, newOwner)
}

// Supply is a paid mutator transaction binding the contract method 0xa99aad89.
//
// Solidity: function supply((address,address,address,address,uint256) marketParams, uint256 assets, uint256 shares, address onBehalf, bytes data) returns(uint256, uint256)
func (_Morpho *MorphoTransactor) Supply(opts *bind.TransactOpts, marketParams MarketParams, assets *big.Int, shares *big.Int, onBehalf common.Address, data []byte) (*types.Transaction, error) {
	return _Morpho.contract.Transact(opts, "supply", marketParams, assets, shares, onBehalf, data)
}

// Supply is a paid mutator transaction binding the contract method 0xa99aad89.
//
// Solidity: function supply((address,address,address,address,uint256) marketParams, uint256 assets, uint256 shares, address onBehalf, bytes data) returns(uint256, uint256)
func (_Morpho *MorphoSession) Supply(marketParams MarketParams, assets *big.Int, shares *big.Int, onBehalf common.Address, data []byte) (*types.Transaction, error) {
	return _Morpho.Contract.Supply(&_Morpho.TransactOpts, marketParams, assets, shares, onBehalf, data)
}

// Supply is a paid mutator transaction binding the contract method 0xa99aad89.
//
// Solidity: function supply((address,address,address,address,uint256) marketParams, uint256 assets, uint256 shares, address onBehalf, bytes data) returns(uint256, uint256)
func (_Morpho *MorphoTransactorSession) Supply(marketParams MarketParams, assets *big.Int, shares *big.Int, onBehalf common.Address, data []byte) (*types.Transaction, error) {
	return _Morpho.Contract.Supply(&_Morpho.TransactOpts, marketParams, assets, shares, onBehalf, data)
}

// SupplyCollateral is a paid mutator transaction binding the contract method 0x238d6579.
//
// Solidity: function supplyCollateral((address,address,address,address,uint256) marketParams, uint256 assets, address onBehalf, bytes data) returns()
func (_Morpho *MorphoTransactor) SupplyCollateral(opts *bind.TransactOpts, marketParams MarketParams, assets *big.Int, onBehalf common.Address, data []byte) (*types.Transaction, error) {
	return _Morpho.contract.Transact(opts, "supplyCollateral", marketParams, assets, onBehalf, data)
}

// SupplyCollateral is a paid mutator transaction binding the contract method 0x238d6579.
//
// Solidity: function supplyCollateral((address,address,address,address,uint256) marketParams, uint256 assets, address onBehalf, bytes data) returns()
func (_Morpho *MorphoSession) SupplyCollateral(marketParams MarketParams, assets *big.Int, onBehalf common.Address, data []byte) (*types.Transaction, error) {
	return _Morpho.Contract.SupplyCollateral(&_Morpho.TransactOpts, marketParams, assets, onBehalf, data)
}

// SupplyCollateral is a paid mutator transaction binding the contract method 0x238d6579.
//
// Solidity: function supplyCollateral((address,address,address,address,uint256) marketParams, uint256 assets, address onBehalf, bytes data) returns()
func (_Morpho *MorphoTransactorSession) SupplyCollateral(marketParams MarketParams, assets *big.Int, onBehalf common.Address, data []byte) (*types.Transaction, error) {
	return _Morpho.Contract.SupplyCollateral(&_Morpho.TransactOpts, marketParams, assets, onBehalf, data)
}

// Withdraw is a paid mutator transaction binding the contract method 0x5c2bea49.
//
// Solidity: function withdraw((address,address,address,address,uint256) marketParams, uint256 assets, uint256 shares, address onBehalf, address receiver) returns(uint256, uint256)
func (_Morpho *MorphoTransactor) Withdraw(opts *bind.TransactOpts, marketParams MarketParams, assets *big.Int, shares *big.Int, onBehalf common.Address, receiver common.Address) (*types.Transaction, error) {
	return _Morpho.contract.Transact(opts, "withdraw", marketParams, assets, shares, onBehalf, receiver)
}

// Withdraw is a paid mutator transaction binding the contract method 0x5c2bea49.
//
// Solidity: function withdraw((address,address,address,address,uint256) marketParams, uint256 assets, uint256 shares, address onBehalf, address receiver) returns(uint256, uint256)
func (_Morpho *MorphoSession) Withdraw(marketParams MarketParams, assets *big.Int, shares *big.Int, onBehalf common.Address, receiver common.Address) (*types.Transaction, error) {
	return _Morpho.Contract.Withdraw(&_Morpho.TransactOpts, marketParams, assets, shares, onBehalf, receiver)
}

// Withdraw is a paid mutator transaction binding the contract method 0x5c2bea49.
//
// Solidity: function withdraw((address,address,address,address,uint256) marketParams, uint256 assets, uint256 shares, address onBehalf, address receiver) returns(uint256, uint256)
func (_Morpho *MorphoTransactorSession) Withdraw(marketParams MarketParams, assets *big.Int, shares *big.Int, onBehalf common.Address, receiver common.Address) (*types.Transaction, error) {
	return _Morpho.Contract.Withdraw(&_Morpho.TransactOpts, marketParams, assets, shares, onBehalf, receiver)
}

// WithdrawCollateral is a paid mutator transaction binding the contract method 0x8720316d.
//
// Solidity: function withdrawCollateral((address,address,address,address,uint256) marketParams, uint256 assets, address onBehalf, address receiver) returns()
func (_Morpho *MorphoTransactor) WithdrawCollateral(opts *bind.TransactOpts, marketParams MarketParams, assets *big.Int, onBehalf common.Address, receiver common.Address) (*types.Transaction, error) {
	return _Morpho.contract.Transact(opts, "withdrawCollateral", marketParams, assets, onBehalf, receiver)
}

// WithdrawCollateral is a paid mutator transaction binding the contract method 0x8720316d.
//
// Solidity: function withdrawCollateral((address,address,address,address,uint256) marketParams, uint256 assets, address onBehalf, address receiver) returns()
func (_Morpho *MorphoSession) WithdrawCollateral(marketParams MarketParams, assets *big.Int, onBehalf common.Address, receiver common.Address) (*types.Transaction, error) {
	return _Morpho.Contract.WithdrawCollateral(&_Morpho.TransactOpts, marketParams, assets, onBehalf, receiver)
}

// WithdrawCollateral is a paid mutator transaction binding the contract method 0x8720316d.
//
// Solidity: function withdrawCollateral((address,address,address,address,uint256) marketParams, uint256 assets, address onBehalf, address receiver) returns()
func (_Morpho *MorphoTransactorSession) WithdrawCollateral(marketParams MarketParams, assets *big.Int, onBehalf common.Address, receiver common.Address) (*types.Transaction, error) {
	return _Morpho.Contract.WithdrawCollateral(&_Morpho.TransactOpts, marketParams, assets, onBehalf, receiver)
}

// MorphoAccrueInterestIterator is returned from FilterAccrueInterest and is used to iterate over the raw logs and unpacked data for AccrueInterest events raised by the Morpho contract.
type MorphoAccrueInterestIterator struct {
	Event *MorphoAccrueInterest // Event containing the contract specifics and raw log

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
func (it *MorphoAccrueInterestIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MorphoAccrueInterest)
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
		it.Event = new(MorphoAccrueInterest)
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
func (it *MorphoAccrueInterestIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MorphoAccrueInterestIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MorphoAccrueInterest represents a AccrueInterest event raised by the Morpho contract.
type MorphoAccrueInterest struct {
	Id             [32]byte
	PrevBorrowRate *big.Int
	Interest       *big.Int
	FeeShares      *big.Int
	Raw            types.Log // Blockchain specific contextual infos
}

// FilterAccrueInterest is a free log retrieval operation binding the contract event 0x9d9bd501d0657d7dfe415f779a620a62b78bc508ddc0891fbbd8b7ac0f8fce87.
//
// Solidity: event AccrueInterest(bytes32 indexed id, uint256 prevBorrowRate, uint256 interest, uint256 feeShares)
func (_Morpho *MorphoFilterer) FilterAccrueInterest(opts *bind.FilterOpts, id [][32]byte) (*MorphoAccrueInterestIterator, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _Morpho.contract.FilterLogs(opts, "AccrueInterest", idRule)
	if err != nil {
		return nil, err
	}
	return &MorphoAccrueInterestIterator{contract: _Morpho.contract, event: "AccrueInterest", logs: logs, sub: sub}, nil
}

// WatchAccrueInterest is a free log subscription operation binding the contract event 0x9d9bd501d0657d7dfe415f779a620a62b78bc508ddc0891fbbd8b7ac0f8fce87.
//
// Solidity: event AccrueInterest(bytes32 indexed id, uint256 prevBorrowRate, uint256 interest, uint256 feeShares)
func (_Morpho *MorphoFilterer) WatchAccrueInterest(opts *bind.WatchOpts, sink chan<- *MorphoAccrueInterest, id [][32]byte) (event.Subscription, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _Morpho.contract.WatchLogs(opts, "AccrueInterest", idRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MorphoAccrueInterest)
				if err := _Morpho.contract.UnpackLog(event, "AccrueInterest", log); err != nil {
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

// ParseAccrueInterest is a log parse operation binding the contract event 0x9d9bd501d0657d7dfe415f779a620a62b78bc508ddc0891fbbd8b7ac0f8fce87.
//
// Solidity: event AccrueInterest(bytes32 indexed id, uint256 prevBorrowRate, uint256 interest, uint256 feeShares)
func (_Morpho *MorphoFilterer) ParseAccrueInterest(log types.Log) (*MorphoAccrueInterest, error) {
	event := new(MorphoAccrueInterest)
	if err := _Morpho.contract.UnpackLog(event, "AccrueInterest", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MorphoBorrowIterator is returned from FilterBorrow and is used to iterate over the raw logs and unpacked data for Borrow events raised by the Morpho contract.
type MorphoBorrowIterator struct {
	Event *MorphoBorrow // Event containing the contract specifics and raw log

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
func (it *MorphoBorrowIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MorphoBorrow)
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
		it.Event = new(MorphoBorrow)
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
func (it *MorphoBorrowIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MorphoBorrowIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MorphoBorrow represents a Borrow event raised by the Morpho contract.
type MorphoBorrow struct {
	Id       [32]byte
	Caller   common.Address
	OnBehalf common.Address
	Receiver common.Address
	Assets   *big.Int
	Shares   *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterBorrow is a free log retrieval operation binding the contract event 0x570954540bed6b1304a87dfe815a5eda4a648f7097a16240dcd85c9b5fd42a43.
//
// Solidity: event Borrow(bytes32 indexed id, address caller, address indexed onBehalf, address indexed receiver, uint256 assets, uint256 shares)
func (_Morpho *MorphoFilterer) FilterBorrow(opts *bind.FilterOpts, id [][32]byte, onBehalf []common.Address, receiver []common.Address) (*MorphoBorrowIterator, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	var onBehalfRule []interface{}
	for _, onBehalfItem := range onBehalf {
		onBehalfRule = append(onBehalfRule, onBehalfItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _Morpho.contract.FilterLogs(opts, "Borrow", idRule, onBehalfRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return &MorphoBorrowIterator{contract: _Morpho.contract, event: "Borrow", logs: logs, sub: sub}, nil
}

// WatchBorrow is a free log subscription operation binding the contract event 0x570954540bed6b1304a87dfe815a5eda4a648f7097a16240dcd85c9b5fd42a43.
//
// Solidity: event Borrow(bytes32 indexed id, address caller, address indexed onBehalf, address indexed receiver, uint256 assets, uint256 shares)
func (_Morpho *MorphoFilterer) WatchBorrow(opts *bind.WatchOpts, sink chan<- *MorphoBorrow, id [][32]byte, onBehalf []common.Address, receiver []common.Address) (event.Subscription, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	var onBehalfRule []interface{}
	for _, onBehalfItem := range onBehalf {
		onBehalfRule = append(onBehalfRule, onBehalfItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _Morpho.contract.WatchLogs(opts, "Borrow", idRule, onBehalfRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MorphoBorrow)
				if err := _Morpho.contract.UnpackLog(event, "Borrow", log); err != nil {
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

// ParseBorrow is a log parse operation binding the contract event 0x570954540bed6b1304a87dfe815a5eda4a648f7097a16240dcd85c9b5fd42a43.
//
// Solidity: event Borrow(bytes32 indexed id, address caller, address indexed onBehalf, address indexed receiver, uint256 assets, uint256 shares)
func (_Morpho *MorphoFilterer) ParseBorrow(log types.Log) (*MorphoBorrow, error) {
	event := new(MorphoBorrow)
	if err := _Morpho.contract.UnpackLog(event, "Borrow", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MorphoCreateMarketIterator is returned from FilterCreateMarket and is used to iterate over the raw logs and unpacked data for CreateMarket events raised by the Morpho contract.
type MorphoCreateMarketIterator struct {
	Event *MorphoCreateMarket // Event containing the contract specifics and raw log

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
func (it *MorphoCreateMarketIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MorphoCreateMarket)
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
		it.Event = new(MorphoCreateMarket)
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
func (it *MorphoCreateMarketIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MorphoCreateMarketIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MorphoCreateMarket represents a CreateMarket event raised by the Morpho contract.
type MorphoCreateMarket struct {
	Id           [32]byte
	MarketParams MarketParams
	Raw          types.Log // Blockchain specific contextual infos
}

// FilterCreateMarket is a free log retrieval operation binding the contract event 0xac4b2400f169220b0c0afdde7a0b32e775ba727ea1cb30b35f935cdaab8683ac.
//
// Solidity: event CreateMarket(bytes32 indexed id, (address,address,address,address,uint256) marketParams)
func (_Morpho *MorphoFilterer) FilterCreateMarket(opts *bind.FilterOpts, id [][32]byte) (*MorphoCreateMarketIterator, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _Morpho.contract.FilterLogs(opts, "CreateMarket", idRule)
	if err != nil {
		return nil, err
	}
	return &MorphoCreateMarketIterator{contract: _Morpho.contract, event: "CreateMarket", logs: logs, sub: sub}, nil
}

// WatchCreateMarket is a free log subscription operation binding the contract event 0xac4b2400f169220b0c0afdde7a0b32e775ba727ea1cb30b35f935cdaab8683ac.
//
// Solidity: event CreateMarket(bytes32 indexed id, (address,address,address,address,uint256) marketParams)
func (_Morpho *MorphoFilterer) WatchCreateMarket(opts *bind.WatchOpts, sink chan<- *MorphoCreateMarket, id [][32]byte) (event.Subscription, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _Morpho.contract.WatchLogs(opts, "CreateMarket", idRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MorphoCreateMarket)
				if err := _Morpho.contract.UnpackLog(event, "CreateMarket", log); err != nil {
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

// ParseCreateMarket is a log parse operation binding the contract event 0xac4b2400f169220b0c0afdde7a0b32e775ba727ea1cb30b35f935cdaab8683ac.
//
// Solidity: event CreateMarket(bytes32 indexed id, (address,address,address,address,uint256) marketParams)
func (_Morpho *MorphoFilterer) ParseCreateMarket(log types.Log) (*MorphoCreateMarket, error) {
	event := new(MorphoCreateMarket)
	if err := _Morpho.contract.UnpackLog(event, "CreateMarket", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MorphoEnableIrmIterator is returned from FilterEnableIrm and is used to iterate over the raw logs and unpacked data for EnableIrm events raised by the Morpho contract.
type MorphoEnableIrmIterator struct {
	Event *MorphoEnableIrm // Event containing the contract specifics and raw log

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
func (it *MorphoEnableIrmIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MorphoEnableIrm)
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
		it.Event = new(MorphoEnableIrm)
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
func (it *MorphoEnableIrmIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MorphoEnableIrmIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MorphoEnableIrm represents a EnableIrm event raised by the Morpho contract.
type MorphoEnableIrm struct {
	Irm common.Address
	Raw types.Log // Blockchain specific contextual infos
}

// FilterEnableIrm is a free log retrieval operation binding the contract event 0x590e04cdebeccba40f566186b9746ad295a4cd358ea4fefaaea6ce79630d96c0.
//
// Solidity: event EnableIrm(address indexed irm)
func (_Morpho *MorphoFilterer) FilterEnableIrm(opts *bind.FilterOpts, irm []common.Address) (*MorphoEnableIrmIterator, error) {

	var irmRule []interface{}
	for _, irmItem := range irm {
		irmRule = append(irmRule, irmItem)
	}

	logs, sub, err := _Morpho.contract.FilterLogs(opts, "EnableIrm", irmRule)
	if err != nil {
		return nil, err
	}
	return &MorphoEnableIrmIterator{contract: _Morpho.contract, event: "EnableIrm", logs: logs, sub: sub}, nil
}

// WatchEnableIrm is a free log subscription operation binding the contract event 0x590e04cdebeccba40f566186b9746ad295a4cd358ea4fefaaea6ce79630d96c0.
//
// Solidity: event EnableIrm(address indexed irm)
func (_Morpho *MorphoFilterer) WatchEnableIrm(opts *bind.WatchOpts, sink chan<- *MorphoEnableIrm, irm []common.Address) (event.Subscription, error) {

	var irmRule []interface{}
	for _, irmItem := range irm {
		irmRule = append(irmRule, irmItem)
	}

	logs, sub, err := _Morpho.contract.WatchLogs(opts, "EnableIrm", irmRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MorphoEnableIrm)
				if err := _Morpho.contract.UnpackLog(event, "EnableIrm", log); err != nil {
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

// ParseEnableIrm is a log parse operation binding the contract event 0x590e04cdebeccba40f566186b9746ad295a4cd358ea4fefaaea6ce79630d96c0.
//
// Solidity: event EnableIrm(address indexed irm)
func (_Morpho *MorphoFilterer) ParseEnableIrm(log types.Log) (*MorphoEnableIrm, error) {
	event := new(MorphoEnableIrm)
	if err := _Morpho.contract.UnpackLog(event, "EnableIrm", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MorphoEnableLltvIterator is returned from FilterEnableLltv and is used to iterate over the raw logs and unpacked data for EnableLltv events raised by the Morpho contract.
type MorphoEnableLltvIterator struct {
	Event *MorphoEnableLltv // Event containing the contract specifics and raw log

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
func (it *MorphoEnableLltvIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MorphoEnableLltv)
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
		it.Event = new(MorphoEnableLltv)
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
func (it *MorphoEnableLltvIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MorphoEnableLltvIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MorphoEnableLltv represents a EnableLltv event raised by the Morpho contract.
type MorphoEnableLltv struct {
	Lltv *big.Int
	Raw  types.Log // Blockchain specific contextual infos
}

// FilterEnableLltv is a free log retrieval operation binding the contract event 0x297b80e7a896fad470c630f6575072d609bde997260ff3db851939405ec29139.
//
// Solidity: event EnableLltv(uint256 lltv)
func (_Morpho *MorphoFilterer) FilterEnableLltv(opts *bind.FilterOpts) (*MorphoEnableLltvIterator, error) {

	logs, sub, err := _Morpho.contract.FilterLogs(opts, "EnableLltv")
	if err != nil {
		return nil, err
	}
	return &MorphoEnableLltvIterator{contract: _Morpho.contract, event: "EnableLltv", logs: logs, sub: sub}, nil
}

// WatchEnableLltv is a free log subscription operation binding the contract event 0x297b80e7a896fad470c630f6575072d609bde997260ff3db851939405ec29139.
//
// Solidity: event EnableLltv(uint256 lltv)
func (_Morpho *MorphoFilterer) WatchEnableLltv(opts *bind.WatchOpts, sink chan<- *MorphoEnableLltv) (event.Subscription, error) {

	logs, sub, err := _Morpho.contract.WatchLogs(opts, "EnableLltv")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MorphoEnableLltv)
				if err := _Morpho.contract.UnpackLog(event, "EnableLltv", log); err != nil {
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

// ParseEnableLltv is a log parse operation binding the contract event 0x297b80e7a896fad470c630f6575072d609bde997260ff3db851939405ec29139.
//
// Solidity: event EnableLltv(uint256 lltv)
func (_Morpho *MorphoFilterer) ParseEnableLltv(log types.Log) (*MorphoEnableLltv, error) {
	event := new(MorphoEnableLltv)
	if err := _Morpho.contract.UnpackLog(event, "EnableLltv", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MorphoFlashLoanIterator is returned from FilterFlashLoan and is used to iterate over the raw logs and unpacked data for FlashLoan events raised by the Morpho contract.
type MorphoFlashLoanIterator struct {
	Event *MorphoFlashLoan // Event containing the contract specifics and raw log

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
func (it *MorphoFlashLoanIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MorphoFlashLoan)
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
		it.Event = new(MorphoFlashLoan)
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
func (it *MorphoFlashLoanIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MorphoFlashLoanIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MorphoFlashLoan represents a FlashLoan event raised by the Morpho contract.
type MorphoFlashLoan struct {
	Caller common.Address
	Token  common.Address
	Assets *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterFlashLoan is a free log retrieval operation binding the contract event 0xc76f1b4fe4396ac07a9fa55a415d4ca430e72651d37d3401f3bed7cb13fc4f12.
//
// Solidity: event FlashLoan(address indexed caller, address indexed token, uint256 assets)
func (_Morpho *MorphoFilterer) FilterFlashLoan(opts *bind.FilterOpts, caller []common.Address, token []common.Address) (*MorphoFlashLoanIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _Morpho.contract.FilterLogs(opts, "FlashLoan", callerRule, tokenRule)
	if err != nil {
		return nil, err
	}
	return &MorphoFlashLoanIterator{contract: _Morpho.contract, event: "FlashLoan", logs: logs, sub: sub}, nil
}

// WatchFlashLoan is a free log subscription operation binding the contract event 0xc76f1b4fe4396ac07a9fa55a415d4ca430e72651d37d3401f3bed7cb13fc4f12.
//
// Solidity: event FlashLoan(address indexed caller, address indexed token, uint256 assets)
func (_Morpho *MorphoFilterer) WatchFlashLoan(opts *bind.WatchOpts, sink chan<- *MorphoFlashLoan, caller []common.Address, token []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var tokenRule []interface{}
	for _, tokenItem := range token {
		tokenRule = append(tokenRule, tokenItem)
	}

	logs, sub, err := _Morpho.contract.WatchLogs(opts, "FlashLoan", callerRule, tokenRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MorphoFlashLoan)
				if err := _Morpho.contract.UnpackLog(event, "FlashLoan", log); err != nil {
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

// ParseFlashLoan is a log parse operation binding the contract event 0xc76f1b4fe4396ac07a9fa55a415d4ca430e72651d37d3401f3bed7cb13fc4f12.
//
// Solidity: event FlashLoan(address indexed caller, address indexed token, uint256 assets)
func (_Morpho *MorphoFilterer) ParseFlashLoan(log types.Log) (*MorphoFlashLoan, error) {
	event := new(MorphoFlashLoan)
	if err := _Morpho.contract.UnpackLog(event, "FlashLoan", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MorphoIncrementNonceIterator is returned from FilterIncrementNonce and is used to iterate over the raw logs and unpacked data for IncrementNonce events raised by the Morpho contract.
type MorphoIncrementNonceIterator struct {
	Event *MorphoIncrementNonce // Event containing the contract specifics and raw log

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
func (it *MorphoIncrementNonceIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MorphoIncrementNonce)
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
		it.Event = new(MorphoIncrementNonce)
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
func (it *MorphoIncrementNonceIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MorphoIncrementNonceIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MorphoIncrementNonce represents a IncrementNonce event raised by the Morpho contract.
type MorphoIncrementNonce struct {
	Caller     common.Address
	Authorizer common.Address
	UsedNonce  *big.Int
	Raw        types.Log // Blockchain specific contextual infos
}

// FilterIncrementNonce is a free log retrieval operation binding the contract event 0xa58af1a0c70dba0c7aa60d1a1a147ebd61000d1690a968828ac718bca927f2c7.
//
// Solidity: event IncrementNonce(address indexed caller, address indexed authorizer, uint256 usedNonce)
func (_Morpho *MorphoFilterer) FilterIncrementNonce(opts *bind.FilterOpts, caller []common.Address, authorizer []common.Address) (*MorphoIncrementNonceIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var authorizerRule []interface{}
	for _, authorizerItem := range authorizer {
		authorizerRule = append(authorizerRule, authorizerItem)
	}

	logs, sub, err := _Morpho.contract.FilterLogs(opts, "IncrementNonce", callerRule, authorizerRule)
	if err != nil {
		return nil, err
	}
	return &MorphoIncrementNonceIterator{contract: _Morpho.contract, event: "IncrementNonce", logs: logs, sub: sub}, nil
}

// WatchIncrementNonce is a free log subscription operation binding the contract event 0xa58af1a0c70dba0c7aa60d1a1a147ebd61000d1690a968828ac718bca927f2c7.
//
// Solidity: event IncrementNonce(address indexed caller, address indexed authorizer, uint256 usedNonce)
func (_Morpho *MorphoFilterer) WatchIncrementNonce(opts *bind.WatchOpts, sink chan<- *MorphoIncrementNonce, caller []common.Address, authorizer []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var authorizerRule []interface{}
	for _, authorizerItem := range authorizer {
		authorizerRule = append(authorizerRule, authorizerItem)
	}

	logs, sub, err := _Morpho.contract.WatchLogs(opts, "IncrementNonce", callerRule, authorizerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MorphoIncrementNonce)
				if err := _Morpho.contract.UnpackLog(event, "IncrementNonce", log); err != nil {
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

// ParseIncrementNonce is a log parse operation binding the contract event 0xa58af1a0c70dba0c7aa60d1a1a147ebd61000d1690a968828ac718bca927f2c7.
//
// Solidity: event IncrementNonce(address indexed caller, address indexed authorizer, uint256 usedNonce)
func (_Morpho *MorphoFilterer) ParseIncrementNonce(log types.Log) (*MorphoIncrementNonce, error) {
	event := new(MorphoIncrementNonce)
	if err := _Morpho.contract.UnpackLog(event, "IncrementNonce", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MorphoLiquidateIterator is returned from FilterLiquidate and is used to iterate over the raw logs and unpacked data for Liquidate events raised by the Morpho contract.
type MorphoLiquidateIterator struct {
	Event *MorphoLiquidate // Event containing the contract specifics and raw log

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
func (it *MorphoLiquidateIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MorphoLiquidate)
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
		it.Event = new(MorphoLiquidate)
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
func (it *MorphoLiquidateIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MorphoLiquidateIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MorphoLiquidate represents a Liquidate event raised by the Morpho contract.
type MorphoLiquidate struct {
	Id            [32]byte
	Caller        common.Address
	Borrower      common.Address
	RepaidAssets  *big.Int
	RepaidShares  *big.Int
	SeizedAssets  *big.Int
	BadDebtAssets *big.Int
	BadDebtShares *big.Int
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterLiquidate is a free log retrieval operation binding the contract event 0xa4946ede45d0c6f06a0f5ce92c9ad3b4751452d2fe0e25010783bcab57a67e41.
//
// Solidity: event Liquidate(bytes32 indexed id, address indexed caller, address indexed borrower, uint256 repaidAssets, uint256 repaidShares, uint256 seizedAssets, uint256 badDebtAssets, uint256 badDebtShares)
func (_Morpho *MorphoFilterer) FilterLiquidate(opts *bind.FilterOpts, id [][32]byte, caller []common.Address, borrower []common.Address) (*MorphoLiquidateIterator, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var borrowerRule []interface{}
	for _, borrowerItem := range borrower {
		borrowerRule = append(borrowerRule, borrowerItem)
	}

	logs, sub, err := _Morpho.contract.FilterLogs(opts, "Liquidate", idRule, callerRule, borrowerRule)
	if err != nil {
		return nil, err
	}
	return &MorphoLiquidateIterator{contract: _Morpho.contract, event: "Liquidate", logs: logs, sub: sub}, nil
}

// WatchLiquidate is a free log subscription operation binding the contract event 0xa4946ede45d0c6f06a0f5ce92c9ad3b4751452d2fe0e25010783bcab57a67e41.
//
// Solidity: event Liquidate(bytes32 indexed id, address indexed caller, address indexed borrower, uint256 repaidAssets, uint256 repaidShares, uint256 seizedAssets, uint256 badDebtAssets, uint256 badDebtShares)
func (_Morpho *MorphoFilterer) WatchLiquidate(opts *bind.WatchOpts, sink chan<- *MorphoLiquidate, id [][32]byte, caller []common.Address, borrower []common.Address) (event.Subscription, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var borrowerRule []interface{}
	for _, borrowerItem := range borrower {
		borrowerRule = append(borrowerRule, borrowerItem)
	}

	logs, sub, err := _Morpho.contract.WatchLogs(opts, "Liquidate", idRule, callerRule, borrowerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MorphoLiquidate)
				if err := _Morpho.contract.UnpackLog(event, "Liquidate", log); err != nil {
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

// ParseLiquidate is a log parse operation binding the contract event 0xa4946ede45d0c6f06a0f5ce92c9ad3b4751452d2fe0e25010783bcab57a67e41.
//
// Solidity: event Liquidate(bytes32 indexed id, address indexed caller, address indexed borrower, uint256 repaidAssets, uint256 repaidShares, uint256 seizedAssets, uint256 badDebtAssets, uint256 badDebtShares)
func (_Morpho *MorphoFilterer) ParseLiquidate(log types.Log) (*MorphoLiquidate, error) {
	event := new(MorphoLiquidate)
	if err := _Morpho.contract.UnpackLog(event, "Liquidate", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MorphoRepayIterator is returned from FilterRepay and is used to iterate over the raw logs and unpacked data for Repay events raised by the Morpho contract.
type MorphoRepayIterator struct {
	Event *MorphoRepay // Event containing the contract specifics and raw log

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
func (it *MorphoRepayIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MorphoRepay)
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
		it.Event = new(MorphoRepay)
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
func (it *MorphoRepayIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MorphoRepayIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MorphoRepay represents a Repay event raised by the Morpho contract.
type MorphoRepay struct {
	Id       [32]byte
	Caller   common.Address
	OnBehalf common.Address
	Assets   *big.Int
	Shares   *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterRepay is a free log retrieval operation binding the contract event 0x52acb05cebbd3cd39715469f22afbf5a17496295ef3bc9bb5944056c63ccaa09.
//
// Solidity: event Repay(bytes32 indexed id, address indexed caller, address indexed onBehalf, uint256 assets, uint256 shares)
func (_Morpho *MorphoFilterer) FilterRepay(opts *bind.FilterOpts, id [][32]byte, caller []common.Address, onBehalf []common.Address) (*MorphoRepayIterator, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var onBehalfRule []interface{}
	for _, onBehalfItem := range onBehalf {
		onBehalfRule = append(onBehalfRule, onBehalfItem)
	}

	logs, sub, err := _Morpho.contract.FilterLogs(opts, "Repay", idRule, callerRule, onBehalfRule)
	if err != nil {
		return nil, err
	}
	return &MorphoRepayIterator{contract: _Morpho.contract, event: "Repay", logs: logs, sub: sub}, nil
}

// WatchRepay is a free log subscription operation binding the contract event 0x52acb05cebbd3cd39715469f22afbf5a17496295ef3bc9bb5944056c63ccaa09.
//
// Solidity: event Repay(bytes32 indexed id, address indexed caller, address indexed onBehalf, uint256 assets, uint256 shares)
func (_Morpho *MorphoFilterer) WatchRepay(opts *bind.WatchOpts, sink chan<- *MorphoRepay, id [][32]byte, caller []common.Address, onBehalf []common.Address) (event.Subscription, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var onBehalfRule []interface{}
	for _, onBehalfItem := range onBehalf {
		onBehalfRule = append(onBehalfRule, onBehalfItem)
	}

	logs, sub, err := _Morpho.contract.WatchLogs(opts, "Repay", idRule, callerRule, onBehalfRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MorphoRepay)
				if err := _Morpho.contract.UnpackLog(event, "Repay", log); err != nil {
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

// ParseRepay is a log parse operation binding the contract event 0x52acb05cebbd3cd39715469f22afbf5a17496295ef3bc9bb5944056c63ccaa09.
//
// Solidity: event Repay(bytes32 indexed id, address indexed caller, address indexed onBehalf, uint256 assets, uint256 shares)
func (_Morpho *MorphoFilterer) ParseRepay(log types.Log) (*MorphoRepay, error) {
	event := new(MorphoRepay)
	if err := _Morpho.contract.UnpackLog(event, "Repay", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MorphoSetAuthorizationIterator is returned from FilterSetAuthorization and is used to iterate over the raw logs and unpacked data for SetAuthorization events raised by the Morpho contract.
type MorphoSetAuthorizationIterator struct {
	Event *MorphoSetAuthorization // Event containing the contract specifics and raw log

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
func (it *MorphoSetAuthorizationIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MorphoSetAuthorization)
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
		it.Event = new(MorphoSetAuthorization)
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
func (it *MorphoSetAuthorizationIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MorphoSetAuthorizationIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MorphoSetAuthorization represents a SetAuthorization event raised by the Morpho contract.
type MorphoSetAuthorization struct {
	Caller          common.Address
	Authorizer      common.Address
	Authorized      common.Address
	NewIsAuthorized bool
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterSetAuthorization is a free log retrieval operation binding the contract event 0xd5e969f01efe921d3f766bdebad25f0a05e3f237311f56482bf132d0326309c0.
//
// Solidity: event SetAuthorization(address indexed caller, address indexed authorizer, address indexed authorized, bool newIsAuthorized)
func (_Morpho *MorphoFilterer) FilterSetAuthorization(opts *bind.FilterOpts, caller []common.Address, authorizer []common.Address, authorized []common.Address) (*MorphoSetAuthorizationIterator, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var authorizerRule []interface{}
	for _, authorizerItem := range authorizer {
		authorizerRule = append(authorizerRule, authorizerItem)
	}
	var authorizedRule []interface{}
	for _, authorizedItem := range authorized {
		authorizedRule = append(authorizedRule, authorizedItem)
	}

	logs, sub, err := _Morpho.contract.FilterLogs(opts, "SetAuthorization", callerRule, authorizerRule, authorizedRule)
	if err != nil {
		return nil, err
	}
	return &MorphoSetAuthorizationIterator{contract: _Morpho.contract, event: "SetAuthorization", logs: logs, sub: sub}, nil
}

// WatchSetAuthorization is a free log subscription operation binding the contract event 0xd5e969f01efe921d3f766bdebad25f0a05e3f237311f56482bf132d0326309c0.
//
// Solidity: event SetAuthorization(address indexed caller, address indexed authorizer, address indexed authorized, bool newIsAuthorized)
func (_Morpho *MorphoFilterer) WatchSetAuthorization(opts *bind.WatchOpts, sink chan<- *MorphoSetAuthorization, caller []common.Address, authorizer []common.Address, authorized []common.Address) (event.Subscription, error) {

	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var authorizerRule []interface{}
	for _, authorizerItem := range authorizer {
		authorizerRule = append(authorizerRule, authorizerItem)
	}
	var authorizedRule []interface{}
	for _, authorizedItem := range authorized {
		authorizedRule = append(authorizedRule, authorizedItem)
	}

	logs, sub, err := _Morpho.contract.WatchLogs(opts, "SetAuthorization", callerRule, authorizerRule, authorizedRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MorphoSetAuthorization)
				if err := _Morpho.contract.UnpackLog(event, "SetAuthorization", log); err != nil {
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

// ParseSetAuthorization is a log parse operation binding the contract event 0xd5e969f01efe921d3f766bdebad25f0a05e3f237311f56482bf132d0326309c0.
//
// Solidity: event SetAuthorization(address indexed caller, address indexed authorizer, address indexed authorized, bool newIsAuthorized)
func (_Morpho *MorphoFilterer) ParseSetAuthorization(log types.Log) (*MorphoSetAuthorization, error) {
	event := new(MorphoSetAuthorization)
	if err := _Morpho.contract.UnpackLog(event, "SetAuthorization", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MorphoSetFeeIterator is returned from FilterSetFee and is used to iterate over the raw logs and unpacked data for SetFee events raised by the Morpho contract.
type MorphoSetFeeIterator struct {
	Event *MorphoSetFee // Event containing the contract specifics and raw log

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
func (it *MorphoSetFeeIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MorphoSetFee)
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
		it.Event = new(MorphoSetFee)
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
func (it *MorphoSetFeeIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MorphoSetFeeIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MorphoSetFee represents a SetFee event raised by the Morpho contract.
type MorphoSetFee struct {
	Id     [32]byte
	NewFee *big.Int
	Raw    types.Log // Blockchain specific contextual infos
}

// FilterSetFee is a free log retrieval operation binding the contract event 0x139d6f58e9a127229667c8e3b36e88890a66cfc8ab1024ddc513e189e125b75b.
//
// Solidity: event SetFee(bytes32 indexed id, uint256 newFee)
func (_Morpho *MorphoFilterer) FilterSetFee(opts *bind.FilterOpts, id [][32]byte) (*MorphoSetFeeIterator, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _Morpho.contract.FilterLogs(opts, "SetFee", idRule)
	if err != nil {
		return nil, err
	}
	return &MorphoSetFeeIterator{contract: _Morpho.contract, event: "SetFee", logs: logs, sub: sub}, nil
}

// WatchSetFee is a free log subscription operation binding the contract event 0x139d6f58e9a127229667c8e3b36e88890a66cfc8ab1024ddc513e189e125b75b.
//
// Solidity: event SetFee(bytes32 indexed id, uint256 newFee)
func (_Morpho *MorphoFilterer) WatchSetFee(opts *bind.WatchOpts, sink chan<- *MorphoSetFee, id [][32]byte) (event.Subscription, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	logs, sub, err := _Morpho.contract.WatchLogs(opts, "SetFee", idRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MorphoSetFee)
				if err := _Morpho.contract.UnpackLog(event, "SetFee", log); err != nil {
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

// ParseSetFee is a log parse operation binding the contract event 0x139d6f58e9a127229667c8e3b36e88890a66cfc8ab1024ddc513e189e125b75b.
//
// Solidity: event SetFee(bytes32 indexed id, uint256 newFee)
func (_Morpho *MorphoFilterer) ParseSetFee(log types.Log) (*MorphoSetFee, error) {
	event := new(MorphoSetFee)
	if err := _Morpho.contract.UnpackLog(event, "SetFee", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MorphoSetFeeRecipientIterator is returned from FilterSetFeeRecipient and is used to iterate over the raw logs and unpacked data for SetFeeRecipient events raised by the Morpho contract.
type MorphoSetFeeRecipientIterator struct {
	Event *MorphoSetFeeRecipient // Event containing the contract specifics and raw log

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
func (it *MorphoSetFeeRecipientIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MorphoSetFeeRecipient)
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
		it.Event = new(MorphoSetFeeRecipient)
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
func (it *MorphoSetFeeRecipientIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MorphoSetFeeRecipientIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MorphoSetFeeRecipient represents a SetFeeRecipient event raised by the Morpho contract.
type MorphoSetFeeRecipient struct {
	NewFeeRecipient common.Address
	Raw             types.Log // Blockchain specific contextual infos
}

// FilterSetFeeRecipient is a free log retrieval operation binding the contract event 0x2e979f80fe4d43055c584cf4a8467c55875ea36728fc37176c05acd784eb7a73.
//
// Solidity: event SetFeeRecipient(address indexed newFeeRecipient)
func (_Morpho *MorphoFilterer) FilterSetFeeRecipient(opts *bind.FilterOpts, newFeeRecipient []common.Address) (*MorphoSetFeeRecipientIterator, error) {

	var newFeeRecipientRule []interface{}
	for _, newFeeRecipientItem := range newFeeRecipient {
		newFeeRecipientRule = append(newFeeRecipientRule, newFeeRecipientItem)
	}

	logs, sub, err := _Morpho.contract.FilterLogs(opts, "SetFeeRecipient", newFeeRecipientRule)
	if err != nil {
		return nil, err
	}
	return &MorphoSetFeeRecipientIterator{contract: _Morpho.contract, event: "SetFeeRecipient", logs: logs, sub: sub}, nil
}

// WatchSetFeeRecipient is a free log subscription operation binding the contract event 0x2e979f80fe4d43055c584cf4a8467c55875ea36728fc37176c05acd784eb7a73.
//
// Solidity: event SetFeeRecipient(address indexed newFeeRecipient)
func (_Morpho *MorphoFilterer) WatchSetFeeRecipient(opts *bind.WatchOpts, sink chan<- *MorphoSetFeeRecipient, newFeeRecipient []common.Address) (event.Subscription, error) {

	var newFeeRecipientRule []interface{}
	for _, newFeeRecipientItem := range newFeeRecipient {
		newFeeRecipientRule = append(newFeeRecipientRule, newFeeRecipientItem)
	}

	logs, sub, err := _Morpho.contract.WatchLogs(opts, "SetFeeRecipient", newFeeRecipientRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MorphoSetFeeRecipient)
				if err := _Morpho.contract.UnpackLog(event, "SetFeeRecipient", log); err != nil {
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

// ParseSetFeeRecipient is a log parse operation binding the contract event 0x2e979f80fe4d43055c584cf4a8467c55875ea36728fc37176c05acd784eb7a73.
//
// Solidity: event SetFeeRecipient(address indexed newFeeRecipient)
func (_Morpho *MorphoFilterer) ParseSetFeeRecipient(log types.Log) (*MorphoSetFeeRecipient, error) {
	event := new(MorphoSetFeeRecipient)
	if err := _Morpho.contract.UnpackLog(event, "SetFeeRecipient", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MorphoSetOwnerIterator is returned from FilterSetOwner and is used to iterate over the raw logs and unpacked data for SetOwner events raised by the Morpho contract.
type MorphoSetOwnerIterator struct {
	Event *MorphoSetOwner // Event containing the contract specifics and raw log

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
func (it *MorphoSetOwnerIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MorphoSetOwner)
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
		it.Event = new(MorphoSetOwner)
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
func (it *MorphoSetOwnerIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MorphoSetOwnerIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MorphoSetOwner represents a SetOwner event raised by the Morpho contract.
type MorphoSetOwner struct {
	NewOwner common.Address
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterSetOwner is a free log retrieval operation binding the contract event 0x167d3e9c1016ab80e58802ca9da10ce5c6a0f4debc46a2e7a2cd9e56899a4fb5.
//
// Solidity: event SetOwner(address indexed newOwner)
func (_Morpho *MorphoFilterer) FilterSetOwner(opts *bind.FilterOpts, newOwner []common.Address) (*MorphoSetOwnerIterator, error) {

	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _Morpho.contract.FilterLogs(opts, "SetOwner", newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &MorphoSetOwnerIterator{contract: _Morpho.contract, event: "SetOwner", logs: logs, sub: sub}, nil
}

// WatchSetOwner is a free log subscription operation binding the contract event 0x167d3e9c1016ab80e58802ca9da10ce5c6a0f4debc46a2e7a2cd9e56899a4fb5.
//
// Solidity: event SetOwner(address indexed newOwner)
func (_Morpho *MorphoFilterer) WatchSetOwner(opts *bind.WatchOpts, sink chan<- *MorphoSetOwner, newOwner []common.Address) (event.Subscription, error) {

	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _Morpho.contract.WatchLogs(opts, "SetOwner", newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MorphoSetOwner)
				if err := _Morpho.contract.UnpackLog(event, "SetOwner", log); err != nil {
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

// ParseSetOwner is a log parse operation binding the contract event 0x167d3e9c1016ab80e58802ca9da10ce5c6a0f4debc46a2e7a2cd9e56899a4fb5.
//
// Solidity: event SetOwner(address indexed newOwner)
func (_Morpho *MorphoFilterer) ParseSetOwner(log types.Log) (*MorphoSetOwner, error) {
	event := new(MorphoSetOwner)
	if err := _Morpho.contract.UnpackLog(event, "SetOwner", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MorphoSupplyIterator is returned from FilterSupply and is used to iterate over the raw logs and unpacked data for Supply events raised by the Morpho contract.
type MorphoSupplyIterator struct {
	Event *MorphoSupply // Event containing the contract specifics and raw log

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
func (it *MorphoSupplyIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MorphoSupply)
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
		it.Event = new(MorphoSupply)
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
func (it *MorphoSupplyIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MorphoSupplyIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MorphoSupply represents a Supply event raised by the Morpho contract.
type MorphoSupply struct {
	Id       [32]byte
	Caller   common.Address
	OnBehalf common.Address
	Assets   *big.Int
	Shares   *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterSupply is a free log retrieval operation binding the contract event 0xedf8870433c83823eb071d3df1caa8d008f12f6440918c20d75a3602cda30fe0.
//
// Solidity: event Supply(bytes32 indexed id, address indexed caller, address indexed onBehalf, uint256 assets, uint256 shares)
func (_Morpho *MorphoFilterer) FilterSupply(opts *bind.FilterOpts, id [][32]byte, caller []common.Address, onBehalf []common.Address) (*MorphoSupplyIterator, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var onBehalfRule []interface{}
	for _, onBehalfItem := range onBehalf {
		onBehalfRule = append(onBehalfRule, onBehalfItem)
	}

	logs, sub, err := _Morpho.contract.FilterLogs(opts, "Supply", idRule, callerRule, onBehalfRule)
	if err != nil {
		return nil, err
	}
	return &MorphoSupplyIterator{contract: _Morpho.contract, event: "Supply", logs: logs, sub: sub}, nil
}

// WatchSupply is a free log subscription operation binding the contract event 0xedf8870433c83823eb071d3df1caa8d008f12f6440918c20d75a3602cda30fe0.
//
// Solidity: event Supply(bytes32 indexed id, address indexed caller, address indexed onBehalf, uint256 assets, uint256 shares)
func (_Morpho *MorphoFilterer) WatchSupply(opts *bind.WatchOpts, sink chan<- *MorphoSupply, id [][32]byte, caller []common.Address, onBehalf []common.Address) (event.Subscription, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var onBehalfRule []interface{}
	for _, onBehalfItem := range onBehalf {
		onBehalfRule = append(onBehalfRule, onBehalfItem)
	}

	logs, sub, err := _Morpho.contract.WatchLogs(opts, "Supply", idRule, callerRule, onBehalfRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MorphoSupply)
				if err := _Morpho.contract.UnpackLog(event, "Supply", log); err != nil {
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

// ParseSupply is a log parse operation binding the contract event 0xedf8870433c83823eb071d3df1caa8d008f12f6440918c20d75a3602cda30fe0.
//
// Solidity: event Supply(bytes32 indexed id, address indexed caller, address indexed onBehalf, uint256 assets, uint256 shares)
func (_Morpho *MorphoFilterer) ParseSupply(log types.Log) (*MorphoSupply, error) {
	event := new(MorphoSupply)
	if err := _Morpho.contract.UnpackLog(event, "Supply", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MorphoSupplyCollateralIterator is returned from FilterSupplyCollateral and is used to iterate over the raw logs and unpacked data for SupplyCollateral events raised by the Morpho contract.
type MorphoSupplyCollateralIterator struct {
	Event *MorphoSupplyCollateral // Event containing the contract specifics and raw log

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
func (it *MorphoSupplyCollateralIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MorphoSupplyCollateral)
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
		it.Event = new(MorphoSupplyCollateral)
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
func (it *MorphoSupplyCollateralIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MorphoSupplyCollateralIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MorphoSupplyCollateral represents a SupplyCollateral event raised by the Morpho contract.
type MorphoSupplyCollateral struct {
	Id       [32]byte
	Caller   common.Address
	OnBehalf common.Address
	Assets   *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterSupplyCollateral is a free log retrieval operation binding the contract event 0xa3b9472a1399e17e123f3c2e6586c23e504184d504de59cdaa2b375e880c6184.
//
// Solidity: event SupplyCollateral(bytes32 indexed id, address indexed caller, address indexed onBehalf, uint256 assets)
func (_Morpho *MorphoFilterer) FilterSupplyCollateral(opts *bind.FilterOpts, id [][32]byte, caller []common.Address, onBehalf []common.Address) (*MorphoSupplyCollateralIterator, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var onBehalfRule []interface{}
	for _, onBehalfItem := range onBehalf {
		onBehalfRule = append(onBehalfRule, onBehalfItem)
	}

	logs, sub, err := _Morpho.contract.FilterLogs(opts, "SupplyCollateral", idRule, callerRule, onBehalfRule)
	if err != nil {
		return nil, err
	}
	return &MorphoSupplyCollateralIterator{contract: _Morpho.contract, event: "SupplyCollateral", logs: logs, sub: sub}, nil
}

// WatchSupplyCollateral is a free log subscription operation binding the contract event 0xa3b9472a1399e17e123f3c2e6586c23e504184d504de59cdaa2b375e880c6184.
//
// Solidity: event SupplyCollateral(bytes32 indexed id, address indexed caller, address indexed onBehalf, uint256 assets)
func (_Morpho *MorphoFilterer) WatchSupplyCollateral(opts *bind.WatchOpts, sink chan<- *MorphoSupplyCollateral, id [][32]byte, caller []common.Address, onBehalf []common.Address) (event.Subscription, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}
	var callerRule []interface{}
	for _, callerItem := range caller {
		callerRule = append(callerRule, callerItem)
	}
	var onBehalfRule []interface{}
	for _, onBehalfItem := range onBehalf {
		onBehalfRule = append(onBehalfRule, onBehalfItem)
	}

	logs, sub, err := _Morpho.contract.WatchLogs(opts, "SupplyCollateral", idRule, callerRule, onBehalfRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MorphoSupplyCollateral)
				if err := _Morpho.contract.UnpackLog(event, "SupplyCollateral", log); err != nil {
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

// ParseSupplyCollateral is a log parse operation binding the contract event 0xa3b9472a1399e17e123f3c2e6586c23e504184d504de59cdaa2b375e880c6184.
//
// Solidity: event SupplyCollateral(bytes32 indexed id, address indexed caller, address indexed onBehalf, uint256 assets)
func (_Morpho *MorphoFilterer) ParseSupplyCollateral(log types.Log) (*MorphoSupplyCollateral, error) {
	event := new(MorphoSupplyCollateral)
	if err := _Morpho.contract.UnpackLog(event, "SupplyCollateral", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MorphoWithdrawIterator is returned from FilterWithdraw and is used to iterate over the raw logs and unpacked data for Withdraw events raised by the Morpho contract.
type MorphoWithdrawIterator struct {
	Event *MorphoWithdraw // Event containing the contract specifics and raw log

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
func (it *MorphoWithdrawIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MorphoWithdraw)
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
		it.Event = new(MorphoWithdraw)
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
func (it *MorphoWithdrawIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MorphoWithdrawIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MorphoWithdraw represents a Withdraw event raised by the Morpho contract.
type MorphoWithdraw struct {
	Id       [32]byte
	Caller   common.Address
	OnBehalf common.Address
	Receiver common.Address
	Assets   *big.Int
	Shares   *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterWithdraw is a free log retrieval operation binding the contract event 0xa56fc0ad5702ec05ce63666221f796fb62437c32db1aa1aa075fc6484cf58fbf.
//
// Solidity: event Withdraw(bytes32 indexed id, address caller, address indexed onBehalf, address indexed receiver, uint256 assets, uint256 shares)
func (_Morpho *MorphoFilterer) FilterWithdraw(opts *bind.FilterOpts, id [][32]byte, onBehalf []common.Address, receiver []common.Address) (*MorphoWithdrawIterator, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	var onBehalfRule []interface{}
	for _, onBehalfItem := range onBehalf {
		onBehalfRule = append(onBehalfRule, onBehalfItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _Morpho.contract.FilterLogs(opts, "Withdraw", idRule, onBehalfRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return &MorphoWithdrawIterator{contract: _Morpho.contract, event: "Withdraw", logs: logs, sub: sub}, nil
}

// WatchWithdraw is a free log subscription operation binding the contract event 0xa56fc0ad5702ec05ce63666221f796fb62437c32db1aa1aa075fc6484cf58fbf.
//
// Solidity: event Withdraw(bytes32 indexed id, address caller, address indexed onBehalf, address indexed receiver, uint256 assets, uint256 shares)
func (_Morpho *MorphoFilterer) WatchWithdraw(opts *bind.WatchOpts, sink chan<- *MorphoWithdraw, id [][32]byte, onBehalf []common.Address, receiver []common.Address) (event.Subscription, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	var onBehalfRule []interface{}
	for _, onBehalfItem := range onBehalf {
		onBehalfRule = append(onBehalfRule, onBehalfItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _Morpho.contract.WatchLogs(opts, "Withdraw", idRule, onBehalfRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MorphoWithdraw)
				if err := _Morpho.contract.UnpackLog(event, "Withdraw", log); err != nil {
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

// ParseWithdraw is a log parse operation binding the contract event 0xa56fc0ad5702ec05ce63666221f796fb62437c32db1aa1aa075fc6484cf58fbf.
//
// Solidity: event Withdraw(bytes32 indexed id, address caller, address indexed onBehalf, address indexed receiver, uint256 assets, uint256 shares)
func (_Morpho *MorphoFilterer) ParseWithdraw(log types.Log) (*MorphoWithdraw, error) {
	event := new(MorphoWithdraw)
	if err := _Morpho.contract.UnpackLog(event, "Withdraw", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// MorphoWithdrawCollateralIterator is returned from FilterWithdrawCollateral and is used to iterate over the raw logs and unpacked data for WithdrawCollateral events raised by the Morpho contract.
type MorphoWithdrawCollateralIterator struct {
	Event *MorphoWithdrawCollateral // Event containing the contract specifics and raw log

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
func (it *MorphoWithdrawCollateralIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(MorphoWithdrawCollateral)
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
		it.Event = new(MorphoWithdrawCollateral)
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
func (it *MorphoWithdrawCollateralIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *MorphoWithdrawCollateralIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// MorphoWithdrawCollateral represents a WithdrawCollateral event raised by the Morpho contract.
type MorphoWithdrawCollateral struct {
	Id       [32]byte
	Caller   common.Address
	OnBehalf common.Address
	Receiver common.Address
	Assets   *big.Int
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterWithdrawCollateral is a free log retrieval operation binding the contract event 0xe80ebd7cc9223d7382aab2e0d1d6155c65651f83d53c8b9b06901d167e321142.
//
// Solidity: event WithdrawCollateral(bytes32 indexed id, address caller, address indexed onBehalf, address indexed receiver, uint256 assets)
func (_Morpho *MorphoFilterer) FilterWithdrawCollateral(opts *bind.FilterOpts, id [][32]byte, onBehalf []common.Address, receiver []common.Address) (*MorphoWithdrawCollateralIterator, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	var onBehalfRule []interface{}
	for _, onBehalfItem := range onBehalf {
		onBehalfRule = append(onBehalfRule, onBehalfItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _Morpho.contract.FilterLogs(opts, "WithdrawCollateral", idRule, onBehalfRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return &MorphoWithdrawCollateralIterator{contract: _Morpho.contract, event: "WithdrawCollateral", logs: logs, sub: sub}, nil
}

// WatchWithdrawCollateral is a free log subscription operation binding the contract event 0xe80ebd7cc9223d7382aab2e0d1d6155c65651f83d53c8b9b06901d167e321142.
//
// Solidity: event WithdrawCollateral(bytes32 indexed id, address caller, address indexed onBehalf, address indexed receiver, uint256 assets)
func (_Morpho *MorphoFilterer) WatchWithdrawCollateral(opts *bind.WatchOpts, sink chan<- *MorphoWithdrawCollateral, id [][32]byte, onBehalf []common.Address, receiver []common.Address) (event.Subscription, error) {

	var idRule []interface{}
	for _, idItem := range id {
		idRule = append(idRule, idItem)
	}

	var onBehalfRule []interface{}
	for _, onBehalfItem := range onBehalf {
		onBehalfRule = append(onBehalfRule, onBehalfItem)
	}
	var receiverRule []interface{}
	for _, receiverItem := range receiver {
		receiverRule = append(receiverRule, receiverItem)
	}

	logs, sub, err := _Morpho.contract.WatchLogs(opts, "WithdrawCollateral", idRule, onBehalfRule, receiverRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(MorphoWithdrawCollateral)
				if err := _Morpho.contract.UnpackLog(event, "WithdrawCollateral", log); err != nil {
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

// ParseWithdrawCollateral is a log parse operation binding the contract event 0xe80ebd7cc9223d7382aab2e0d1d6155c65651f83d53c8b9b06901d167e321142.
//
// Solidity: event WithdrawCollateral(bytes32 indexed id, address caller, address indexed onBehalf, address indexed receiver, uint256 assets)
func (_Morpho *MorphoFilterer) ParseWithdrawCollateral(log types.Log) (*MorphoWithdrawCollateral, error) {
	event := new(MorphoWithdrawCollateral)
	if err := _Morpho.contract.UnpackLog(event, "WithdrawCollateral", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
