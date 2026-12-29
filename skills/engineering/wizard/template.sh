#!/usr/bin/env bash
# Copy this template and add one stage per manual step below.
# Keep all instructions literal and free of sensitive data.
stage() {
  local answer
  printf '\n%s\n%s\n' "$1" "$2"
  printf 'Step complete? Enter y to continue or anything else to stop. '
  IFS= read -r answer && [[ "$answer" == y ]]
}

# Example only. Replace the commented line with the agreed stages.
# stage '1/1  Verify the target' 'Check the displayed project name.' || exit 1
