package me.falix.rubimod.item.charge;

import net.fabricmc.fabric.api.item.v1.FabricItem;
import net.minecraft.world.InteractionHand;
import net.minecraft.world.entity.player.Player;
import net.minecraft.world.item.ItemStack;

/**
 * Marks an item that is charged by moving while holding it.
 *
 * <p>Charge changes rewrite the held stack often, so this also tells Fabric
 * not to replay the hand re-equip animation and not to reset block-breaking
 * progress when only the charge changed.
 */
public interface RubyChargeable extends FabricItem {

    @Override
    default boolean allowComponentsUpdateAnimation(Player player, InteractionHand hand, ItemStack oldStack, ItemStack newStack) {
        return oldStack.getItem() != newStack.getItem();
    }

    @Override
    default boolean allowContinuingBlockBreaking(Player player, ItemStack oldStack, ItemStack newStack) {
        return oldStack.getItem() == newStack.getItem();
    }
}
