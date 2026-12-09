//go:build android

package core

import (
	"context"
	"encoding/json"
	"os/exec"
	"strconv"
	"strings"
	"time"
)

// DeviceSetVPNEnabled 启停已有 VPN，不修改始终开启或锁定配置。
func DeviceSetVPNEnabled(enabled bool) bool {
	WaitIfPaused()
	deviceVpnMu.Lock()
	defer deviceVpnMu.Unlock()
	RhinoPrepare()
	result := strings.TrimSpace(RhingEval("_autogo_device", "var _autogo_vpn_check = false; var _autogo_vpn_enabled = "+strconv.FormatBool(enabled)+";"+deviceVPNControlScript))
	if result == "true" {
		return true
	}
	var request struct {
		Package string `json:"package"`
		UserID  int    `json:"userId"`
	}
	if !enabled || json.Unmarshal([]byte(result), &request) != nil || request.Package == "" || request.UserID < 0 {
		return false
	}

	// 与系统启动 VpnService 使用相同的隐式 Intent，但不启用 always-on。
	// 不指定 Component：部分客户端据此识别系统启动并恢复保存的连接。
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := exec.CommandContext(ctx, "/system/bin/am", "start-service", "--user", strconv.Itoa(request.UserID),
		"-a", "android.net.VpnService", "-p", request.Package).Run(); err != nil {
		return false
	}
	// am 成功不等于 VPN 建立；仅在目标应用实际建立接口后返回 true。
	check := "var _autogo_vpn_check = true; var _autogo_vpn_package = " + strconv.Quote(request.Package) + ";" + deviceVPNControlScript
	deadline := time.Now().Add(3 * time.Second)
	for {
		if strings.TrimSpace(RhingEval("_autogo_device", check)) == "true" {
			return true
		}
		if !time.Now().Before(deadline) {
			return false
		}
		time.Sleep(100 * time.Millisecond)
	}
}

const deviceVPNControlScript = `
var _autogo_vpn_last_key;
var _autogo_vpn_last_package;
(function () {
  try {
    var userId = android.os.UserHandle.myUserId();
    var binder = android.os.ServiceManager.getService("vpn_management");
    var manager = binder != null
      ? android.net.IVpnManager.Stub.asInterface(binder)
      : android.net.IConnectivityManager.Stub.asInterface(android.os.ServiceManager.getService("connectivity"));
    if (manager == null) return false;

    var services;
    function vpnServices() {
      if (services == null) {
        var pm = android.app.ActivityThread.getPackageManager();
        services = pm.queryIntentServices(new android.content.Intent("android.net.VpnService"), null, 128, userId).getList();
      }
      return services;
    }
    function owner(config) {
      var name = String(config.user);
      var list = vpnServices();
      for (var i = 0; i < list.size(); i++) {
        var service = list.get(i).serviceInfo;
        if (name == String(service.packageName) || name == String(service.name)) return String(service.packageName);
      }
      return null;
    }
    var config = manager.getVpnConfig(userId);
    if (_autogo_vpn_check) {
      if (config == null || config.legacy || config.interfaze == null
          || owner(config) != _autogo_vpn_package) return false;
      // tun 接口出现可能早于 ConnectivityService 注册网络，不能过早报成功。
      var connectivity = android.net.IConnectivityManager.Stub.asInterface(android.os.ServiceManager.getService("connectivity"));
      var networks = connectivity.getAllNetworks();
      for (var n = 0; n < networks.length; n++) {
        var links = connectivity.getLinkProperties(networks[n]);
        if (links == null || String(links.getInterfaceName()) != String(config.interfaze)) continue;
        var caps;
        try { caps = connectivity.getNetworkCapabilities(networks[n], "com.android.shell", null); }
        catch (e) { try { caps = connectivity.getNetworkCapabilities(networks[n], "com.android.shell"); }
                    catch (e2) { caps = connectivity.getNetworkCapabilities(networks[n]); } }
        if (caps != null && caps.hasTransport(4)) return true;
      }
      return false;
    }
    if (config != null && !config.legacy) {
      var activePackage = owner(config);
      // 当前 VPN 没有 VpnService（例如应用托管的系统 IKEv2）时仍可断开，
      // 但不能冒用该应用 UID 调用启动接口。
      if (!_autogo_vpn_enabled && !manager.prepareVpn(null, "[Legacy VPN]", userId)) return false;
      if (!_autogo_vpn_enabled && manager.getVpnConfig(userId) != null) return false;
      _autogo_vpn_last_package = activePackage == null ? "" : activePackage;
      _autogo_vpn_last_key = null;
      return true;
    }
    var info = manager.getLegacyVpnInfo(userId);
    if (!_autogo_vpn_enabled) {
      if (info == null && config == null) return true;
      if (info != null) {
        _autogo_vpn_last_key = String(info.key);
        _autogo_vpn_last_package = null;
      }
      if (!manager.prepareVpn("[Legacy VPN]", "[Legacy VPN]", userId)) return false;
      return manager.getLegacyVpnInfo(userId) == null && manager.getVpnConfig(userId) == null;
    }
    if (info != null && (info.state == 1 || info.state == 2 || info.state == 3)) {
      _autogo_vpn_last_key = String(info.key);
      _autogo_vpn_last_package = null;
      return true;
    }

    // 只选择用户已授权且支持系统启动的 VpnService；不授予或撤销应用权限。
    var apps = [];
    var list = vpnServices();
    var ops = Packages.com.android.internal.app.IAppOpsService.Stub.asInterface(android.os.ServiceManager.getService("appops"));
    var op = android.app.AppOpsManager.OP_ACTIVATE_VPN;
    for (var i = 0; i < list.size(); i++) {
      var service = list.get(i).serviceInfo;
      if (!service.enabled || !service.applicationInfo.enabled
          || String(service.permission) != "android.permission.BIND_VPN_SERVICE") continue;
      if (service.metaData != null && !service.metaData.getBoolean("android.net.VpnService.SUPPORTS_ALWAYS_ON", true)) continue;
      var pkg = String(service.packageName);
      if (ops.checkOperation(op, service.applicationInfo.uid, pkg) != android.app.AppOpsManager.MODE_ALLOWED) continue;
      if (apps.indexOf(pkg) < 0) apps.push(pkg);
    }

    // 系统内置 VPN 仍使用原配置接口。旧系统没有该接口时不阻断应用 VPN。
    var profiles = [];
    try {
      var keys = manager.listFromVpnProfileStore("VPN_");
      for (var i = 0; keys != null && i < keys.length; i++) {
        var key = String(keys[i]);
        var bytes = manager.getFromVpnProfileStore("VPN_" + key);
        if (bytes == null) continue;
        var profile = Packages.com.android.internal.net.VpnProfile.decode(key, bytes);
        if (profile != null) profiles.push(profile);
      }
    } catch (unsupportedStore) {}
    var selected = null;
    var selectedPackage = null;
    if (_autogo_vpn_last_package != null) {
      if (apps.indexOf(_autogo_vpn_last_package) < 0) return false;
      selectedPackage = _autogo_vpn_last_package;
    } else if (_autogo_vpn_last_key != null) {
      for (var i = 0; i < profiles.length; i++) {
        if (String(profiles[i].key) == _autogo_vpn_last_key) selected = profiles[i];
      }
      if (selected == null) return false;
    } else {
      // 没有明确目标时，只允许唯一配置，不能猜用户想连接哪一个。
      if (apps.length + profiles.length != 1) return false;
      if (apps.length == 1) selectedPackage = apps[0];
      else selected = profiles[0];
    }
    if (selectedPackage != null) {
      if (!manager.prepareVpn(null, selectedPackage, userId)) return false;
      _autogo_vpn_last_package = selectedPackage;
      _autogo_vpn_last_key = null;
      return JSON.stringify({"package": selectedPackage, "userId": userId});
    }
    manager.startLegacyVpn(selected);
    info = manager.getLegacyVpnInfo(userId);
    if (info == null || String(info.key) != String(selected.key)
        || (info.state != 1 && info.state != 2 && info.state != 3)) return false;
    _autogo_vpn_last_key = String(selected.key);
    _autogo_vpn_last_package = null;
    return true;
  } catch (error) {
    return false;
  }
})()
`
