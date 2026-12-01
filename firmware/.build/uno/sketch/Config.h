#line 1 "/home/codex/telescope/firmware/EQ3Controller/Config.h"
#pragma once
#include <stdint.h>

namespace eq3 {
constexpr uint32_t TickUs = 128;
constexpr uint32_t PhaseOne = 1000000000UL; // mHz * microseconds / STEP
constexpr uint8_t HighTicks = 2;
constexpr uint8_t LowTicks = 2;
constexpr uint8_t DirectionTicks = 2;
constexpr uint8_t EnableTicks = 16;
constexpr uint32_t PlanTicks = 8; // 1.024 ms
constexpr uint32_t DefaultHeartbeatMs = 1000;
constexpr uint32_t MinHeartbeatMs = 500;
constexpr uint32_t MaxHeartbeatMs = 10000;
constexpr uint32_t ForegroundMs = 100;
constexpr uint32_t MaxPulseMs = 60000;
constexpr uint32_t DefaultAcceleration = 250000; // mHz / second
constexpr uint32_t MaxAcceleration = 2000000;
constexpr uint32_t HardwareRateCeiling = 1597444; // explicit operator override only
constexpr uint8_t LineBytes = 96; // including terminating NUL, excludes LF
constexpr uint16_t TxBytes = 256;
constexpr uint8_t CacheEntries = 4;
constexpr uint8_t RxBudget = 8;
constexpr uint8_t TxBudget = 16;
}
