package onegas

import "urus.city/projects/hardware/engine/schema"

// All available channel names
const (
	ChannelTemperature schema.Channel = "temperature"
	ChannelGasNH3      schema.Channel = "NH3"
	ChannelGasSO2      schema.Channel = "SO2"
	ChannelGasCH2O     schema.Channel = "CH2O"
	ChannelGasHCL      schema.Channel = "HCL"
	ChannelGasCO       schema.Channel = "CO"
	ChannelGasCO2      schema.Channel = "CO2"
	ChannelGasHF       schema.Channel = "HF"
	ChannelGasNO2      schema.Channel = "NO2"
	ChannelGasH2S      schema.Channel = "H2S"
	ChannelGasCH4      schema.Channel = "CH4"
	ChannelGasCL2      schema.Channel = "CL2"
	ChannelGasO3       schema.Channel = "O3"
	ChannelGasNO       schema.Channel = "NO"

	ChannelGasNH3MgM3  schema.Channel = "NH3_mgm3"
	ChannelGasSO2MgM3  schema.Channel = "SO2_mgm3"
	ChannelGasCH2OMgM3 schema.Channel = "CH2O_mgm3"
	ChannelGasHCLMgM3  schema.Channel = "HCL_mgm3"
	ChannelGasCOMgM3   schema.Channel = "CO_mgm3"
	ChannelGasCO2MgM3  schema.Channel = "CO2_mgm3"
	ChannelGasHFMgM3   schema.Channel = "HF_mgm3"
	ChannelGasNO2MgM3  schema.Channel = "NO2_mgm3"
	ChannelGasH2SMgM3  schema.Channel = "H2S_mgm3"
	ChannelGasCH4MgM3  schema.Channel = "CH4_mgm3"
	ChannelGasCL2MgM3  schema.Channel = "CL2_mgm3"
	ChannelGasO3MgM3   schema.Channel = "O3_mgm3"
	ChannelGasNOMgM3   schema.Channel = "NO_mgm3"

	ChannelGasNoSensor schema.Channel = "NoSensor"
)
