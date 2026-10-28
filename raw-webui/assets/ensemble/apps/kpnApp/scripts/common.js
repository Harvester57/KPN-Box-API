var mobileBreakPoint = 768;

var defaultDhcp = {
  "server": "192.168.2.254",
  "subnetMask": "255.255.255.0",
  "poolStart": "192.168.2.1",
  "poolEnd": "192.168.2.200"
}

// F5359s, KPN Box 12
// BoxV14, KPN Box 14
// WE620242s, SW2
// WE410443B-99s, SW1
// WE420223-99s, Experia 

var gatewayAppNav = 'AppGateway';
var extenderAppNav = 'AppExtender';
var standaloneExtenderNav = 'AppStandaloneExtender';

if (device.width <= 768) {
  gatewayAppNav = 'AppGatewayDrawer';
  standaloneExtenderNav = 'AppStandaloneExtenderDrawer';
var extenderAppNav = 'AppExtenderDrawer';
}

var kpnDeviceTypes = {
  "F5359s": {
    "deviceType": "v12",
    "appNav": gatewayAppNav,
    "deviceTypeLabel": "r@kpn.login.F5359s",
    "deviceImage": "F5359s.png",
    "deviceIcon": 0xe9cc,
    "phonePortCount": 2,
    "lanPortCount": 4,
    "WanPort": "eth4"
  },
  "WE620242s": {
    "deviceType": "sw2",
    "appNav": extenderAppNav,
    "deviceTypeLabel": "r@kpn.login.WE620242s",
    "deviceImage": "WE620242s.png",
    "deviceIcon": 0xe903,
    "phonePortCount": 2,
    "lanPortCount": 2,
    "WanPort": "eth4",
    "macIncrementCalculation": 1 // use this to calculate extra mac addresses for mac filtering
  },
  "WE410443B-99s": {
    "deviceType": "sw1",
    "appNav": extenderAppNav,
    "deviceTypeLabel": "r@kpn.login.sw1",
    "deviceImage": "WE620242s.png",
    "deviceIcon": 0xe903,
    "phonePortCount": 2,
    "lanPortCount": 4,
    "WanPort": "eth4",
    "macIncrementCalculation": 6 // use this to calculate extra mac addresses for mac filtering
  },
  "BoxV14": {
    "deviceType": "v14",
    "appNav": gatewayAppNav,
    "deviceTypeLabel": "r@kpn.login.BoxV14",
    "deviceImage": "BoxV14.png",
    "deviceIcon": 0xE9CE,
    "phonePortCount": 1,
    "lanPortCount": 4,
    "WanPort": "eth4"
  },
  "WE420223-99s": {
    "deviceType": "experia",
    "appNav": extenderAppNav,
    "deviceTypeLabel": "r@kpn.login.Experia",
    "deviceImage": "WE420223-99s.png",
    "deviceIcon": 0xe902,
    "phonePortCount": 2,
    "lanPortCount": 4,
    "WanPort": "eth4",
    "macIncrementCalculation": 3 // use this to calculate extra mac addresses for mac filtering
  }, 
  "H369As": {
    "deviceType": "v10",
    "appNav": gatewayAppNav,
    "deviceTypeLabel": "r@kpn.login.H369As",
    "deviceImage": "H369As.png",
    "deviceIcon": 0xE9CE,
    "phonePortCount": 2,
    "lanPortCount": 4,
    "WanPort": "eth0"
  }, 
  "VRV9517s": {
    "deviceType": "v10a",
    "appNav": gatewayAppNav,
    "deviceTypeLabel": "r@kpn.login.VRV9517s",
    "deviceImage": "VRV9517s.png",
    "deviceIcon": 0xE9CD,
    "phonePortCount": 1,
    "lanPortCount": 3,
    "WanPort": "eth3"
  }, 
  "-": {
    "deviceType": "UNKNOWN",
    "appNav": gatewayAppNav,
    "deviceTypeLabel": "UNKNOWN",
    "deviceImage": "UNKNOWN.png",
    "deviceIcon": 0xe9cc,
    "phonePortCount": 0,
    "lanPortCount": 0,
    "WanPort": "eth4"
  }
};

  
var clientDeviceTypes = {
  'Desktop': {'icon': 0xe912},
  'Mobile': {'icon': 0xe973},
  'Tablet': {'icon': 0xe9aa},
  'Laptop': {'icon': 0xe95f},
  'Computer': {'icon': 0xe95f},
  'Notebook': {'icon': 0xe97d},
  'Game Console': {'icon': 0xe9a4},
  'Smoke Detector': {'icon': 0xe941},
  'Google OnHub': {'icon': 0xe922},
  'Apple TV': {'icon': 0xe9a9},
  'Set-top Box': {'icon': 0xe9b3},
  'Camera': {'icon': 0xe917},
  'TV': {'icon': 0xe9af},
  'HiFi': {'icon': 0xe90c},
  'Phone': {'icon': 0xe980},
  'USB key': {'icon': 0xe985},
  'Printer': {'icon': 0xe96a},
  'Smart bulb': {'icon': 0xe910},
  'Smart Plug': {'icon': 0xe987},
  'Door Sensor': {'icon': 0xe98b},
  'Lock': {'icon': 0xe966},
  'Flood Sensor': {'icon': 0xe938},
  'Smoke Sensor': {'icon': 0xe941},
  'Thermostat': {'icon': 0xe986},
  'Switch': {'icon': 0xe976},
  'Light Switch': {'icon': 0xe9db},
  'WiFiExtender': {'icon': 0xE943},
  'Motion Sensor': {'icon': 0xe987},
  'Window Sensor': {'icon': 0xe9c5},
  'Wi-Fi Access Point': {'icon': 0xe9be},
  'Dimmer light': {'icon': 0xe9da},
  'Fan': {'icon': 0xe96e},
  'Acces Point': {'icon': 0xE8E1},
  'Domestic Robot': {'icon': 0xe996},
  'Extender Wi-Fi Plus': {'icon': 0xe918},
  'Generic Repeater': {'icon': 0xe978},
  'InternetGatewayDevice': {'icon': 0xe9d4}
};


// if mode is unknown, assume it is Master
function isMaster () {
  if ( ensemble.storage.deviceMode == 'Slave' )
    return false;
  else
    return true;
}


function updateWifiRadioFlags (get2gRadio,get5gRadio) {
    var bandwidth2g = get2gRadio.status.CurrentOperatingChannelBandwidth;
    var bandwidth5g = get5gRadio.status.CurrentOperatingChannelBandwidth;
    var operatingStandards2g = get2gRadio.status.OperatingStandards;
    var operatingStandards5g = get5gRadio.status.OperatingStandards;
    var channel2g = get2gRadio.status.AutoChannelEnable;
    var channel5g = get5gRadio.status.AutoChannelEnable;

    ensemble.storage.customWifiFlag = false;
    ensemble.storage.olderWifiFlag = false;
    ensemble.storage.wifi5WifiFlag = false;
    ensemble.storage.wifi6WifiFlag = false;

    if (bandwidth2g == '20MHz' && operatingStandards2g == 'b,g,n' && channel2g == true && bandwidth5g == '40MHz' && operatingStandards5g == 'a,n,ac' && channel5g == true ) {
        ensemble.storage.olderWifiFlag = true;
    } else if (bandwidth2g == '20MHz' && operatingStandards2g == 'g,n' && channel2g == true && bandwidth5g == '80MHz' && operatingStandards5g == 'a,n,ac' && channel5g == true ) {
        ensemble.storage.wifi5WifiFlag = true;
    } else if (bandwidth2g == '20MHz' && operatingStandards2g == 'g,n,ax' && channel2g == true && bandwidth5g == '160MHz' && operatingStandards5g == 'a,n,ac,ax' && channel5g == true ) {
        ensemble.storage.wifi6WifiFlag = true;
    } else {
        ensemble.storage.customWifiFlag = true;
    }
}

function getDeviceCommercialName (productClass) {
  if (kpnDeviceTypes[productClass] != null) {
    return (kpnDeviceTypes[productClass].deviceTypeLabel);
  } else {
    return "-";
  }
}

function getDeviceIcon (productClass) {
  if (kpnDeviceTypes[productClass] != null) {
    return (kpnDeviceTypes[productClass].deviceIcon);
  } else if (clientDeviceTypes[productClass] != null) {
    return (clientDeviceTypes[productClass].icon);
  } else {
    return 0xe903;
  }
}

function getKpnDeviceType (productClass) {
  if (kpnDeviceTypes[productClass] != null)
    return (kpnDeviceTypes[productClass].deviceType);
  else
    return "";
}

// get QR code string
function getWifiQrCode (ssid, password) {
    var escapedSsid = ssid.replace(/;/g, '\\;');
    var escapedPassword = password.replace(/;/g, '\\;');
    var qrCode = "WIFI:S:" + escapedSsid + ";T:WPA;P:" + escapedPassword + ";;";
    return qrCode;
}

function convertUtcToGmtPlus1(utcTimestamp) {
  // Create a Date object from the UTC timestamp
  var date = new Date(utcTimestamp);

  // Get the UTC hours
  var utcHours = date.getUTCHours();

  // Check if the date is during daylight saving time
  var isDaylightSavingTime = isDST(date);

  // Adjust hours for GMT+1
  var gmtPlus1Hours = utcHours + 1;

  // If it's daylight saving time, add an additional hour
  if (isDaylightSavingTime) {
    gmtPlus1Hours += 1;
  }

  // Set the hours to GMT+1
  date.setUTCHours(gmtPlus1Hours);

  // Format the date string as desired (YYYY-MM-DD HH:mm:ss)
  var gmtPlus1String = formatDate(date);

  return gmtPlus1String;
}


// Function to format the date string as "YYYY-MM-DD HH:mm:ss"
function formatDate(date) {
    var year = date.getUTCFullYear();
    var month = padZero(date.getUTCMonth() + 1); // Adding 1 because getUTCMonth() returns zero-based month
    var day = padZero(date.getUTCDate());
    var hours = padZero(date.getUTCHours());
    var minutes = padZero(date.getUTCMinutes());
    var seconds = padZero(date.getUTCSeconds());

    return year + '-' + month + '-' + day + ' ' + hours + ':' + minutes + ':' + seconds;
}

// Function to pad a number with leading zeros if it's less than 10
function padZero(num) {
    return (num < 10 ? '0' : '') + num;
}

// Function to check if a date is during daylight saving time in the Netherlands
function isDST(date) {
    var year = date.getUTCFullYear();
    var dstStart = new Date(Date.UTC(year, 2, 31, 1)); // Last Sunday in March
    var dstEnd = new Date(Date.UTC(year, 9, 31, 1)); // Last Sunday in October

    // If the date is between the last Sunday in March and the last Sunday in October, it's daylight saving time
    return date >= dstStart && date < dstEnd;
}

function formatBytes(bytes) {
  if (bytes == null)
    return "0";

  if (bytes == 0)
    return "0";

  var converstionToGB = 1073741824;
  var GB = 0;
  if (bytes > 0) {
    GB = Math.round(bytes / converstionToGB * 100) / 100;
    return GB + ' GB';
  }
}

function convertUtcToGmtPlus1TimeOnly(utcTime) {
  var utcDate = new Date(utcTime);
  // Get UTC components
  // add one hour for GMT+1
  var hours = utcDate.getUTCHours() + 1; 
  var minutes = utcDate.getUTCMinutes();
  var seconds = utcDate.getUTCSeconds();
  
  // Check if the date is during daylight saving time
  var isDaylightSavingTime = isDST(utcDate);

  // If it's daylight saving time, add an additional hour
  if (isDaylightSavingTime) {
    hours += 1;
  }

  if (hours < 10)
    hours = "0" + hours.toString();
  if (minutes < 10)
    minutes = "0" + minutes.toString();
  if (seconds < 10)
    seconds = "0" + seconds.toString();
  
  return hours + ":" + minutes + ":" + seconds;
}


function formatSpeed(speed) {
  var s = "-";
  
  if (speed >= 1000)
    s = (speed / 1000) + ' Gbps';
  else if (speed >= 0)
    s = speed + ' Mbps';
  else
    s = '0 Mbps';

  return (s);
}

function convertToMbps(speedStr) {
  var values = speedStr.split(" ");

  // Convert the numeric value part to a float
  var numericValue = parseFloat(values[0]);

  // Convert the speed based on the unit
  if (values[1].toLowerCase() === 'gbps') {
    return numericValue * 1000; // 1 Gbps = 1000 Mbps
  } else if (values[1].toLowerCase() === 'mbps') {
    return numericValue; // Already in Mbps
  }
}


function showToast (widget, styles, options) {
  var payload = {
    body: widget,
    styles: styles,
    options: options
  };
  ensemble.showToast(payload);
}

function WifiSwitchshowToast ( status ) {
  var widget = {
    WifiSwitchSuccessToast: {
      inputs: {
        "status": status,
      }
    }
  };
  var styles = {
    padding: 0
  };
  var options = {
    type: 'custom',
    duration: 35,
    dismissible: false,
    alignment: 'center'
  };
  // adding Message here for Accessivility Purposes
  var message = status ? 'r@kpn.home.wifi_radio_toggle_description' : 'r@kpn.home.wifi_radio_toggle_description_being_turned_off';
  var payload = {
    message: message,
    styles: styles,
    options: options
  };
  ensemble.showToast(payload);
}


function getLedIcon (type) {
  var types = {
    "internet": 0xE953,
    "wifi": 0xE9BE,
    "phone": 0xE980,
    "power": 0xE987,
    "tv": 0xE9AF,
    "services": 0xE99C,
    "dsl": 0xE961,
  }

  if (types[type] != null ) {
    return types[type];
  } else {
    return 0xE9C8;
  }

}

function getTitleBarHeight(internetConnected, isMaster, platform, width) {
  if (platform == "ios" || platform == "android")
    return 64;
  else if (internetConnected && isMaster)
    return 120;
  else
    return 172;
}



// convert an IP to an integer that can be used for sorting
function ipToInteger(ip) {
  if (ip != null && ip != "") {
    var parts = ip.split('.');

    if (parts.length != 4) {
      ensemble.debug('Invalid IP address');
      return 0;
    } else {
      return (parseInt(parts[0]) * 256 * 256 * 256) +
        (parseInt(parts[1]) * 256 * 256) +
        (parseInt(parts[2]) * 256) +
        parseInt(parts[3]);
    }
  } else {
    return 0;
  }
}


function getPortSpeedDropdownItems (max) {
  
  var allOptions = [
    { "value": "-1", "label": "Auto" },
    { "value": "10", "label": "10 Mbps" },
    { "value": "100", "label": "100 Mbps" },
    { "value": "1000", "label": "1 Gbps" },
    { "value": "2500", "label": "2.5 Gbps" },
    { "value": "5000", "label": "5 Gbps" },
    { "value": "10000", "label": "10 Gbps" }
  ];

  var deviceOptions = [];

  for (var i = 0; i < allOptions.length; i++) {
    if (parseInt(allOptions[i].value, 10) <= max)
      deviceOptions.push(allOptions[i]);
  }

  return deviceOptions;
}

function getDeviceGlobalIpv6List (devices, mac) {
  var dropdownList = [];
  devices.map(function(d) {
    if (d.Key == mac) {
      if (d.IPv6Address != null && d.IPv6Address.length > 0) {
        d.IPv6Address.map(function(ip) {
          // filter out Local IPs
          if (ip.Scope == "global" && ip.Address != null)
            dropdownList.push(ip.Address);
        });
      }
    }
  });

  return dropdownList;
}


function addColonsToMac(macWithoutColons) {
  var macWithColons = '';
  for (var i = 0; i < macWithoutColons.length; i += 2) {
      macWithColons += macWithoutColons.substr(i, 2);
      if (i < macWithoutColons.length - 2) {
          macWithColons += ':';
      }
  }
  return macWithColons.toUpperCase();
}

function getFirstReachableIpv4(IPv4AddressArray) {
    var result = "";
    
    // first check if there is an IP with no error
    IPv4AddressArray.map((ip) => {
        if ( ip.Address != null && ip.Status != "error" && result != "")
            result = ip.Address;
    });

    // if all IPs have error state, return first one
    if (result == "")
        result = IPv4AddressArray[0].Address

    return result;
}

function getFirewallLevelLabel ( value ) {
    var label = "-";
    if (value == "Low")
        label = "r@kpn.security.firewall_level_low";
    else if (value == "Medium")
        label = "r@kpn.security.firewall_level_medium";
    else if (value == "High")
        label = "r@kpn.security.firewall_level_high";
    else if (value == "Custom")
        label = "r@kpn.security.firewall_level_custom";
    
    return label;
}

function getWifiSpeed(download,upload) {
    var d = '0';
    if (download != null) {
    if (download>1000000)
        d = (download / 1000000).toFixed(2) + ' Gbps';
    else if (download>0)
        d = (download / 1000).toFixed(2) + ' Mbps';
    }

    var u = '0';
    if (upload != null) {
    if (upload>1000000)
        u = (upload / 1000000).toFixed(2) + ' Gbps';
    else if (upload>0)
        u = (upload / 1000).toFixed(2) + ' Mbps';
    }
    return (d + ' / ' + u);
}

function incrementMAC(mac, increment) {
    var hexParts = mac.split(':');
    var numericValue = parseInt(hexParts.join(''), 16);
    var incrementedValue = numericValue + increment;
    var incrementedHex = incrementedValue.toString(16).padStart(12, '0');
    
    var newMac = [];
    for (var i = 0; i < 12; i += 2) {
    newMac.push(incrementedHex.substring(i, i + 2));
    }
    return newMac.join(':').toUpperCase();
}

//macFiltering to always whitelist extenders
//we'll do MAC + MAC+1
function getExtenderMacsToBeWhiteListed() {
    var extenders = ensemble.storage.extenders;
    var plus1 = {};
    extenders.entries().forEach(function(entry) {
        plus1[entry.value.BaseMac] = {name: entry.value.Name};
        var incrementedMac = incrementMAC(entry.value.BaseMac, entry.value.MacIncrementCalculation);
        plus1[incrementedMac] = {name: entry.value.Name, incrementedMac: true};
    });
    return plus1;
}
function getMacFilteringObjectForExtenders() {
    var i = 1;
    var entry = {};
    var extenders = getExtenderMacsToBeWhiteListed();
    extenders.keys().forEach(function(mac) {
    entry[i.toString()] = { "MACAddress": mac };
    i = i + 1;
    });
    return entry;
    //ensemble.storage.macFilteringObject = entry;
}

function setMacFilteringObject(addExtenders) {
    var i = 1;
    var entry = {};
    var extenderMacs = getExtenderMacsToBeWhiteListed().keys();
    var allFilteredDevicesUnique = ensemble.storage.filteredDevicesMac.unique();

    if (addExtenders == true) {
    extenderMacs.forEach(function(mac) {
        if ( allFilteredDevicesUnique.indexOf(mac) == -1 ) {
        allFilteredDevicesUnique.push(mac);
        }
    });
    }

    allFilteredDevicesUnique.map(function(mac) {
    var iString = i.toString();
    entry[iString] = { "MACAddress": mac };
    i = i + 1;
    });
    ensemble.storage.macFilteringObject = entry;
}

// return true if one client device is whitelisted
// must exclude extenders when counting
function hasMinimumOneClientDeviceWhitelsited (macFilteringDevices) {
    var result = false;
    var extenderMacs = getExtenderMacsToBeWhiteListed();
    macFilteringDevices.map( (mac) => {
    if (extenderMacs.keys().indexOf(mac) == -1)
        result = true;
    });
    return result;
}


function getDeviceName(mac, devices) {
    var name = "-";
    var extenderMacs = getExtenderMacsToBeWhiteListed();
    devices.map(function(thisDevice) {
    if (thisDevice.Key == mac)
        name = thisDevice.Name;
    else if ( extenderMacs[mac] != null ) 
        name = extenderMacs[mac]['name'];
    });
    return(name);
}

function isMacRandomized (mac) {
    // if second character of mac is either of [2,6,A,E], it is randomized
    var randomizedMacIndicator = ['2','6','A','E'];
    var secondCharOfMac = mac.substring(1,2);

    if (randomizedMacIndicator.indexOf(secondCharOfMac) > -1)
    return true;
    else
    return false;
}

function validateNewPassword(password,  CharacterCountPass, CharacterCountFail, complexityPass, complexityFail, asciiPass, asciiFail
  , repeatingCharacterPass, repeatingCharacterFail
) {
  var passwordConditionsMet = 0;
  var CharacterCountRegex = /^.{10,128}$/;
  
  if (CharacterCountRegex.test(password)) {
    CharacterCountPass.visible = true;
    CharacterCountFail.visible = false;
    passwordConditionsMet++;
  } else {
    CharacterCountPass.visible = false;
    CharacterCountFail.visible = true;
  }

  var complexityRegex = /^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)(?=.*[^a-zA-Z\d])/;
  
  if (complexityRegex.test(password)) {
    complexityFail.visible = false;
    complexityPass.visible = true;
    passwordConditionsMet++;
  } else {
    complexityFail.visible = true;
    complexityPass.visible = false;
  }

  var asciiRegex = /^[\x20-\x7E]+$/; 
  if (asciiRegex.test(password)) {
    asciiFail.visible = false;
    asciiPass.visible = true;
    passwordConditionsMet++;
  } else {
    asciiFail.visible = true;
    asciiPass.visible = false;
  }
  var repeatingCharRegex = /(.)\1{2,}/;
  if(repeatingCharRegex.test(password)){
    repeatingCharacterPass.visible = false
    repeatingCharacterFail.visible = true
  }
  else{
    repeatingCharacterPass.visible = true
    repeatingCharacterFail.visible = false
    passwordConditionsMet++;
  }

  if (passwordConditionsMet === 4) {
      return true
  } else {
    return false
  }
}

function validateConfirmPassword(password){
  var passwordConditionsMet = 0;
  var CharacterCountRegex = /^.{10,128}$/;
  
  if (CharacterCountRegex.test(password)) {
    passwordConditionsMet++;
  }

  var complexityRegex = /^(?=.*[a-z])(?=.*[A-Z])(?=.*\d)(?=.*[^a-zA-Z\d])/;
  
  if (complexityRegex.test(password)) {
    passwordConditionsMet++;
  }

  var asciiRegex = /^[\x20-\x7E]+$/; 
  if (asciiRegex.test(password)) {
    passwordConditionsMet++;
  }
  var repeatingCharRegex = /(.)\1{2,}/;
  if(!repeatingCharRegex.test(password)){
    passwordConditionsMet++;
  }

  if (passwordConditionsMet === 4) {
      return true
  } else {
    return false
  }
}


