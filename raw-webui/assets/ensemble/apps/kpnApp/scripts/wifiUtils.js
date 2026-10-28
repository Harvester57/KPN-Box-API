
    // These modes should not be presented to user as a wifi security mode option
    // Use this array to filter out these options
    var securityModesToFilterOut = [
        "None",
        "WPA-WPA2-Personal"
      ];
  
  
      function filterWifiSecurityModes (availableOptions) {
        availableOptions = availableOptions.replaceAll(" ",""); // remove any spaces
        var availableOptionsArr = availableOptions.split(",");
        var newArr = availableOptionsArr.filter( function(i) { securityModesToFilterOut.indexOf(i) == -1; });
        return newArr;
      }
  
  
      // return true if device supports WPA3 so we can show/hide relevant features
      function deviceSupportsWpa3 (availableOptions) {
        return availableOptions.includes("WPA3");
      }
  
      function setWifiPmfItems (SecurityMode) {
          var items = [];
  
          var requiredOption = {
              "label": "r@kpn.wifi.required",
              "value": "Required"
          }
          var offOption = {
              "label": "r@kpn.wifi.off",
              "value": "Disabled"
          }
          var optionalOption = {
              "label": "r@kpn.wifi.optional",
              "value": "Optional"
          }
  
          if (SecurityMode == "WPA3-Personal")
              items = [requiredOption];
          else if (SecurityMode == "WPA2-WPA3-Personal")
              items = [requiredOption,optionalOption];
          else
              items = [offOption,requiredOption,optionalOption];
  
          return items;
      }
  
      function setWifiPmfValue (SecurityMode) {
          if (SecurityMode == "WPA3-Personal")
              return "Required";
          else if (SecurityMode == "WPA2-WPA3-Personal")
              return "Required";
          else
              return "Disabled";
      }
  
      function getRadioStandardsDropdownItems (deviceType,radioType) {
        var wifiRadioStandards = {
          "v12": {
            "r2.4": [ "g,n,ax", "g,n", "b,g,n", "n,ax", "b,g,n,ax" ],
            "r5.0": [ "a,n,ac,ax", "a,n,ac", "a,n", "n,ac,ax", "ac,ax", "ax" ]
          },
          "v14": {
            "r2.4": [ "g,n,ax", "g,n", "b,g,n", "n,ax", "b,g,n,ax" ],
            "r5.0": [ "a,n,ac,ax", "a,n,ac", "a,n", "n,ac,ax", "ac,ax", "ax" ]
          },
          "sw2": {
            "r2.4": [ "g,n,ax", "g,n", "b,g,n", "n,ax", "b,g,n,ax" ],
            "r5.0": [ "a,n,ac,ax", "a,n,ac", "a,n", "n,ac,ax", "ac,ax", "ax" ]
          },
          "sw1": {
            "r2.4": [ "n", "g,n", "b,g,n" ],
            "r5.0": [ "a,n,ac", "a,n", "n,ac", "ac" ]
          },
          "v10": {
            "r2.4": [ "n", "g,n", "b,g,n" ],
            "r5.0": [ "a,n,ac", "a,n", "n,ac", "ac" ]
          },
          "v10a": {
            "r2.4": [ "n", "g,n", "b,g,n" ],
            "r5.0": [ "a,n,ac", "a,n", "n,ac", "ac" ]
          },
          "experia": {
            "r2.4": [ "n", "g,n", "b,g,n" ],
            "r5.0": [ "a,n,ac", "a,n", "n,ac", "ac" ]
          }
        }
  
        var d = wifiRadioStandards[deviceType];
        var result = d[radioType];
  
        return result;
      }
  
  
      function getRadioBandwidthDropdownItems (max) {
        var maxSupported = [
          {
            label: "Auto",
            value: "AUTO"
          },{
            label: "20MHz",
            value: "20MHz"
          },{
            label: "40MHz",
            value: "40MHz"
          },{
            label: "80MHz",
            value: "80MHz"
          },{
            label: "160MHz",
            value: "160MHz"
          }
        ];
        var bandwidthDropdown = [];
        for (var i = 0; i < maxSupported.length; i++) {
          bandwidthDropdown.push(maxSupported[i]);
          if (maxSupported[i].value == max)
            break;
        }
        return bandwidthDropdown;
      }
  