package fourgas

import "urus.city/projects/hardware/engine/schema"

// All available channel names
const (
	ChannelTemperature schema.Channel = "temperature"
	ChannelHumidity    schema.Channel = "humidity"
	ChannelPressure    schema.Channel = "pressure"

	ChannelGasCO2  schema.Channel = "CO2"
	ChannelGasHF   schema.Channel = "HF"
	ChannelGasSO2  schema.Channel = "SO2"
	ChannelGasNO   schema.Channel = "NO"
	ChannelGasH2S  schema.Channel = "H2S"
	ChannelGasNH3  schema.Channel = "NH3"
	ChannelGasCH4  schema.Channel = "CH4"
	ChannelGasCO   schema.Channel = "CO"
	ChannelGasHCL  schema.Channel = "HCL"
	ChannelGasCL2  schema.Channel = "CL2"
	ChannelGasNO2  schema.Channel = "NO2"
	ChannelGasO3   schema.Channel = "O3"
	ChannelGasCH2O schema.Channel = "CH2O"

	ChannelGasCO2MgM3  schema.Channel = "CO2_mgm3"
	ChannelGasHFMgM3   schema.Channel = "HF_mgm3"
	ChannelGasSO2MgM3  schema.Channel = "SO2_mgm3"
	ChannelGasNOMgM3   schema.Channel = "NO_mgm3"
	ChannelGasH2SMgM3  schema.Channel = "H2S_mgm3"
	ChannelGasNH3MgM3  schema.Channel = "NH3_mgm3"
	ChannelGasCH4MgM3  schema.Channel = "CH4_mgm3"
	ChannelGasCOMgM3   schema.Channel = "CO_mgm3"
	ChannelGasHCLMgM3  schema.Channel = "HCL_mgm3"
	ChannelGasCL2MgM3  schema.Channel = "CL2_mgm3"
	ChannelGasNO2MgM3  schema.Channel = "NO2_mgm3"
	ChannelGasO3MgM3   schema.Channel = "O3_mgm3"
	ChannelGasCH2OMgM3 schema.Channel = "CH2O_mgm3"

	ChannelGasCO2Current  schema.Channel = "CO2_current"
	ChannelGasHFCurrent   schema.Channel = "HF_current"
	ChannelGasSO2Current  schema.Channel = "SO2_current"
	ChannelGasNOCurrent   schema.Channel = "NO_current"
	ChannelGasH2SCurrent  schema.Channel = "H2S_current"
	ChannelGasNH3Current  schema.Channel = "NH3_current"
	ChannelGasCH4Current  schema.Channel = "CH4_current"
	ChannelGasCOCurrent   schema.Channel = "CO_current"
	ChannelGasHCLCurrent  schema.Channel = "HCL_current"
	ChannelGasCL2Current  schema.Channel = "CL2_current"
	ChannelGasNO2Current  schema.Channel = "NO2_current"
	ChannelGasO3Current   schema.Channel = "O3_current"
	ChannelGasCH2OCurrent schema.Channel = "CH2O_current"

	ChannelGasNoSensor schema.Channel = "NoSensor"
)
