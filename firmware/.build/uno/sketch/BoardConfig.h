#line 1 "/home/codex/telescope/firmware/EQ3Controller/BoardConfig.h"
#pragma once
#include <stdint.h>
namespace eq3 {
// Uno PORTB bits map exactly to D8..D13. Never configure PORTC (A0..A5).
constexpr uint8_t RaStep = 0, RaDir = 1, RaEnable = 2;
constexpr uint8_t DecStep = 3, DecDir = 4, DecEnable = 5;
constexpr uint8_t DisabledOutputs = (1U << RaEnable) | (1U << DecEnable);
}
