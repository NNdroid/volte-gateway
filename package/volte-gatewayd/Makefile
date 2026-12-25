include $(TOPDIR)/rules.mk

PKG_NAME:=volte-gatewayd
PKG_VERSION:=0.1.0
PKG_RELEASE:=2

PKG_BUILD_DIR:=$(BUILD_DIR)/$(PKG_NAME)-$(PKG_VERSION)
PKG_LICENSE:=Apache-2.0

include $(INCLUDE_DIR)/package.mk
include $(INCLUDE_DIR)/golang-package.mk

GO_PKG:=github.com/NNdroid/volte-gatewayd
GO_PKG_BUILD_PKG:=./

define Package/volte-gatewayd
  SECTION:=utils
  CATEGORY:=Utilities
  TITLE:=VoLTE Gateway management daemon
  DEPENDS:=+dbus
endef

define Package/volte-gatewayd/description
 Read-only ModemManager D-Bus status collector. It does not configure the modem,
 select MBN profiles, issue AT commands, or manage the cellular data connection.
endef

define Package/volte-gatewayd/conffiles
/etc/config/volte-gateway
endef

define Build/Prepare
	mkdir -p $(PKG_BUILD_DIR)
	$(CP) ./src/. $(PKG_BUILD_DIR)/
endef

define Package/volte-gatewayd/install
	$(INSTALL_DIR) $(1)/usr/bin
	$(INSTALL_BIN) $(PKG_INSTALL_DIR)/usr/bin/volte-gatewayd $(1)/usr/bin/volte-gatewayd
	$(INSTALL_DIR) $(1)/etc/init.d
	$(INSTALL_BIN) ./files/volte-gatewayd.init $(1)/etc/init.d/volte-gatewayd
	$(INSTALL_DIR) $(1)/etc/config
	$(INSTALL_CONF) ./files/volte-gateway.config $(1)/etc/config/volte-gateway
endef

$(eval $(call GoBinPackage,volte-gatewayd))
$(eval $(call BuildPackage,volte-gatewayd))
