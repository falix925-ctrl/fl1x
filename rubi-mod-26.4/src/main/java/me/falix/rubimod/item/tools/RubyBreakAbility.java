package me.falix.rubimod.item.tools;

import net.minecraft.core.BlockPos;
import net.minecraft.server.level.ServerPlayer;
import net.minecraft.world.item.ItemStack;
import net.minecraft.world.level.Level;
import net.minecraft.world.level.block.state.BlockState;

/**
 * A Ruby tool with an automatic ability that triggers after its holder breaks
 * a block. Called from {@link RubyAbilities#register()} through Fabric's
 * block-break event, so it works in both survival and creative.
 */
public interface RubyBreakAbility {

    /**
     * Called on the server after {@code player} broke {@code state} at
     * {@code pos} with {@code tool} in the main hand, while not sneaking and
     * not inside another ability.
     */
    void onBlockBroken(ItemStack tool, ServerPlayer player, Level level, BlockPos pos, BlockState state);
}
