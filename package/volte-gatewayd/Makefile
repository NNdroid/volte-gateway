include $(TOPDIR)/rules.mk

PKG_NAME:=volte-gatewayd
PKG_VERSION:=0.1.0
PKG_RELEASE:=2
PKG_BUILD_DEPENDS:=golang/host
PKG_BUILD_PARALLEL:=1
PKG_BUILD_DIR:=$(BUILD_DIR)/$(PKG_NAME)-$(PKG_VERSION)
PKG_LICENSE:=Apache-2.0

GO_PKG:=github.com/NNdroid/volte-gatewayd

include $(INCLUDE_DIR)/package.mk
include $(TOPDIR)/feeds/packages/lang/golang/golang-package.mk

define Package/volte-gatewayd
  SECTION:=utils
  CATEGORY:=Utilities
  TITLE:=VoLTE Gateway management daemon
  DEPENDS:=$(GO_ARCH_DEPENDS) +dbus +modemmanager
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
	$(call GoPackage/Package/Install/Bin,$(1))
	$(INSTALL_DIR) $(1)/etc/init.d
	$(INSTALL_BIN) ./files/volte-gatewayd.init $(1)/etc/init.d/volte-gatewayd
	$(INSTALL_DIR) $(1)/etc/config
	$(INSTALL_CONF) ./files/volte-gateway.config $(1)/etc/config/volte-gateway
endef

$(eval $(call GoBinPackage,volte-gatewayd))
$(eval $(call BuildPackage,volte-gatewayd))
