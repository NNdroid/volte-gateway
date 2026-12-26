include $(TOPDIR)/rules.mk

PKG_NAME:=volte-gateway-ubus
PKG_VERSION:=0.1.0
PKG_RELEASE:=1

PKG_BUILD_DIR:=$(BUILD_DIR)/$(PKG_NAME)-$(PKG_VERSION)

include $(INCLUDE_DIR)/package.mk

define Package/volte-gateway-ubus
  SECTION:=utils
  CATEGORY:=Utilities
  TITLE:=VoLTE Gateway ubus status bridge
  DEPENDS:=+libubus +libubox +volte-gatewayd
endef

define Package/volte-gateway-ubus/description
 Read-only ubus object exposing the status snapshot produced by volte-gatewayd.
endef

define Build/Prepare
	mkdir -p $(PKG_BUILD_DIR)
	$(CP) ./src/* $(PKG_BUILD_DIR)/
endef

define Build/Compile
	$(TARGET_CC) $(TARGET_CPPFLAGS) $(TARGET_CFLAGS) -Wall -Wextra -Werror \
		-o $(PKG_BUILD_DIR)/volte-gateway-ubus $(PKG_BUILD_DIR)/main.c \
		$(TARGET_LDFLAGS) -lubus -lubox
endef

define Package/volte-gateway-ubus/install
	$(INSTALL_DIR) $(1)/usr/sbin
	$(INSTALL_BIN) $(PKG_BUILD_DIR)/volte-gateway-ubus $(1)/usr/sbin/
	$(INSTALL_DIR) $(1)/etc/init.d
	$(INSTALL_BIN) ./files/volte-gateway-ubus.init $(1)/etc/init.d/volte-gateway-ubus
endef

$(eval $(call BuildPackage,volte-gateway-ubus))
