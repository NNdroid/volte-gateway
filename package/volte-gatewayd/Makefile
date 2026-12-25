include $(TOPDIR)/rules.mk

PKG_NAME:=volte-gatewayd
PKG_VERSION:=0.1.0
PKG_RELEASE:=1

PKG_BUILD_DIR:=$(BUILD_DIR)/$(PKG_NAME)-$(PKG_VERSION)
PKG_LICENSE:=Apache-2.0
PKG_LICENSE_FILES:=LICENSE

include $(INCLUDE_DIR)/package.mk
include $(INCLUDE_DIR)/golang-package.mk

define Package/volte-gatewayd
  SECTION:=utils
  CATEGORY:=Utilities
  TITLE:=VoLTE Gateway management daemon
  DEPENDS:=+dbus +modemmanager +asterisk
endef

define Package/volte-gatewayd/description
 Backend service foundation for a Quectel VoLTE gateway. ModemManager remains
 responsible for cellular data; voice control is enabled only after port and
 firmware validation.
endef

define Package/volte-gatewayd/conffiles
/etc/config/volte-gateway
endef

define Package/volte-gatewayd/install
	$(INSTALL_DIR) $(1)/usr/sbin
	$(INSTALL_BIN) $(PKG_INSTALL_DIR)/usr/bin/volte-gatewayd $(1)/usr/sbin/volte-gatewayd
	$(INSTALL_DIR) $(1)/etc/init.d
	$(INSTALL_BIN) ./files/volte-gatewayd.init $(1)/etc/init.d/volte-gatewayd
	$(INSTALL_DIR) $(1)/etc/config
	$(INSTALL_CONF) ./files/volte-gateway.config $(1)/etc/config/volte-gateway
endef

$(eval $(call BuildPackage,volte-gatewayd))
