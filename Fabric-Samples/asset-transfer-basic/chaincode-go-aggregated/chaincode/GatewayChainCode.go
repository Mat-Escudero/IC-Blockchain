package chaincode

import (
	"encoding/json"
	"fmt"

	"github.com/hyperledger/fabric-contract-api-go/v2/contractapi"
)

// SmartContract provides functions for managing an Asset
type SmartContract struct {
	contractapi.Contract
}

// Asset describes basic details of what makes up a simple asset
// Insert struct field in alphabetic order => to achieve determinism across languages
// golang keeps the order when marshal to json but doesn't order automatically
type Asset struct {
	ID           string `json:"ID"`
	GatewayID    string `json:"GatewayID"`
	SensorType   string `json:"SensorType"`
	StartTime    string `json:"StartTime"`
	EndTime      string `json:"EndTime"`
	AvgValue     string `json:"AvgValue"`
	MinValue     string `json:"MinValue"`
	MaxValue     string `json:"MaxValue"`
	SampleCount  int    `json:"SampleCount"`
	OwnerOrg     string `json:"OwnerOrg"`
	AccessPolicy string `json:"AccessPolicy"`
}


// InitLedger adds a base set of assets to the ledger
func (s *SmartContract) InitLedger(ctx contractapi.TransactionContextInterface) error {
	assets := []Asset{
		{
			ID: "batch1", GatewayID: "gw1", SensorType: "temperature",
			StartTime: "2026-02-11T08:00:00Z", EndTime: "2026-02-11T08:10:00Z",
			AvgValue: "23.1", MinValue: "22.8", MaxValue: "23.5",
			SampleCount: 5, OwnerOrg: "Org1", AccessPolicy: "Org1,Org2",
		},
		{
			ID: "batch2", GatewayID: "gw2", SensorType: "humidity",
			StartTime: "2026-02-11T08:00:00Z", EndTime: "2026-02-11T08:10:00Z",
			AvgValue: "45.0", MinValue: "44.5", MaxValue: "45.5",
			SampleCount: 5, OwnerOrg: "Org2", AccessPolicy: "Org1,Org2",
		},
	}

	for _, asset := range assets {
		assetJSON, err := json.Marshal(asset)
		if err != nil {
			return err
		}

		err = ctx.GetStub().PutState(asset.ID, assetJSON)
		if err != nil {
			return fmt.Errorf("failed to put to world state. %v", err)
		}
	}

	return nil
}

// CreateAsset issues a new asset to the world state with given details.
func (s *SmartContract) CreateAsset(
	ctx contractapi.TransactionContextInterface,
	id string,
	gatewayID string,
	sensorType string,
	startTime string,
	endTime string,
	avgValue string,
	minValue string,
	maxValue string,
	sampleCount int,
	ownerOrg string,
	accessPolicy string,
) error {

	exists, err := s.AssetExists(ctx, id)
	if err != nil {
		return err
	}
	if exists {
		return fmt.Errorf("the asset %s already exists", id)
	}

	asset := Asset{
		ID:           id,
		GatewayID:    gatewayID,
		SensorType:   sensorType,
		StartTime:    startTime,
		EndTime:      endTime,
		AvgValue:     avgValue,
		MinValue:     minValue,
		MaxValue:     maxValue,
		SampleCount:  sampleCount,
		OwnerOrg:     ownerOrg,
		AccessPolicy: accessPolicy,
	}

	assetJSON, err := json.Marshal(asset)
	if err != nil {
		return err
	}

	return ctx.GetStub().PutState(id, assetJSON)
}

// ReadAsset returns the asset stored in the world state with given id.
func (s *SmartContract) ReadAsset(ctx contractapi.TransactionContextInterface, id string) (*Asset, error) {
	assetJSON, err := ctx.GetStub().GetState(id)
	if err != nil {
		return nil, fmt.Errorf("failed to read: %v", err)
	}
	if assetJSON == nil {
		return nil, fmt.Errorf("the asset %s does not exist", id)
	}

	var asset Asset
	err = json.Unmarshal(assetJSON, &asset)
	if err != nil {
		return nil, err
	}

	return &asset, nil
}

// UpdateAsset updates an existing asset in the world state with provided parameters.
func (s *SmartContract) UpdateAsset(
	ctx contractapi.TransactionContextInterface,
	id string,
	gatewayID string,
	sensorType string,
	startTime string,
	endTime string,
	avgValue string,
	minValue string,
	maxValue string,
	sampleCount int,
	ownerOrg string,
	accessPolicy string,
) error {

	exists, err := s.AssetExists(ctx, id)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("the asset %s does not exist", id)
	}

	asset := Asset{
		ID:           id,
		GatewayID:    gatewayID,
		SensorType:   sensorType,
		StartTime:    startTime,
		EndTime:      endTime,
		AvgValue:     avgValue,
		MinValue:     minValue,
		MaxValue:     maxValue,
		SampleCount:  sampleCount,
		OwnerOrg:     ownerOrg,
		AccessPolicy: accessPolicy,
	}

	assetJSON, err := json.Marshal(asset)
	if err != nil {
		return err
	}

	return ctx.GetStub().PutState(id, assetJSON)
}

// DeleteAsset deletes an given asset from the world state.
func (s *SmartContract) DeleteAsset(ctx contractapi.TransactionContextInterface, id string) error {
	exists, err := s.AssetExists(ctx, id)
	if err != nil {
		return err
	}
	if !exists {
		return fmt.Errorf("the asset %s does not exist", id)
	}

	return ctx.GetStub().DelState(id)
}

// DeleteAllAssets deletes all Assets from the world state
func (s *SmartContract) DeleteAllAssets(ctx contractapi.TransactionContextInterface) error {

    resultsIterator, err := ctx.GetStub().GetStateByRange("", "")
    if err != nil {
        return err
    }
    defer resultsIterator.Close()

    for resultsIterator.HasNext() {
        queryResponse, err := resultsIterator.Next()
        if err != nil {
            return err
        }

        err = ctx.GetStub().DelState(queryResponse.Key)
        if err != nil {
            return err
        }
    }

    return nil
}

// AssetExists returns true when asset with given ID exists in world state
func (s *SmartContract) AssetExists(ctx contractapi.TransactionContextInterface, id string) (bool, error) {
	assetJSON, err := ctx.GetStub().GetState(id)
	if err != nil {
		return false, fmt.Errorf("failed to read from world state: %v", err)
	}

	return assetJSON != nil, nil
}

// TransferAsset updates the owner field of asset with given id in world state, and returns the old owner.
func (s *SmartContract) TransferAsset(ctx contractapi.TransactionContextInterface, id string, newOwnerOrg string) (string, error) {
	asset, err := s.ReadAsset(ctx, id)
	if err != nil {
		return "", err
	}

	// Armazena o dono antigo
    oldOwnerOrg := asset.OwnerOrg

    // Atualiza o dono
    asset.OwnerOrg = newOwnerOrg

	assetJSON, err := json.Marshal(asset)
	if err != nil {
		return "", err
	}

	err = ctx.GetStub().PutState(id, assetJSON)
	if err != nil {
		return "", err
	}

	return oldOwnerOrg, nil
}

// GetAllAssets returns all assets found in world state
func (s *SmartContract) GetAllAssets(ctx contractapi.TransactionContextInterface) ([]*Asset, error) {
	// range query with empty string for startKey and endKey does an
	// open-ended query of all assets in the chaincode namespace.
	resultsIterator, err := ctx.GetStub().GetStateByRange("", "")
	if err != nil {
		return nil, err
	}
	defer resultsIterator.Close()

	var assets []*Asset
	for resultsIterator.HasNext() {
		queryResponse, err := resultsIterator.Next()
		if err != nil {
			return nil, err
		}

		var asset Asset
		err = json.Unmarshal(queryResponse.Value, &asset)
		if err != nil {
			return nil, err
		}
		assets = append(assets, &asset)
	}

	return assets, nil
}
